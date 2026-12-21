#!/bin/sh
set -eu

usage() {
    printf '%s\n' 'usage: live-check.sh --bin PATH --root DIR --hat NAME --port N [--format2-bin PATH] [--guard PATH]... [--guard-port P]... [--dry-run]' >&2
    printf '%s\n' 'The root must not exist, including for --dry-run. In --dry-run, PATH may be a planned binary.' >&2
    exit 2
}

refuse() {
    printf 'refused: %s\n' "$1" >&2
    exit 2
}

normalize_port() {
    case $1 in ''|*[!0-9]*) return 1 ;; esac
    number=$1
    while [ "${number#0}" != "$number" ]; do number=${number#0}; done
    [ -n "$number" ] && [ "${#number}" -le 5 ] && [ "$number" -le 65535 ] || return 1
    printf '%s\n' "$number"
}

listening() {
    printf '%s\n' "$2" | awk -v suffix=":$1" '
        substr($4, length($4) - length(suffix) + 1) == suffix { found = 1 }
        END { exit !found }
    '
}

lexical_absolute() {
    case $1 in /*) rest=$1 ;; *) rest=$base_dir/$1 ;; esac
    path=
    while [ -n "$rest" ]; do
        component=${rest%%/*}
        case $component in
            ''|.) ;;
            ..) path=${path%/*} ;;
            *) path=$path/$component ;;
        esac
        case $rest in */*) rest=${rest#*/} ;; *) rest= ;; esac
    done
    printf '%s\n' "${path:-/}"
}

# Keep the output newline until after command substitution so pathnames
# that end with a newline are compared without truncation.
physical_directory() {
    CDPATH= cd -P "$1" && pwd -P && printf '.'
}

bin= format2_bin= root= hat= port= dry_run=0 guards=0 guard_ports=0
# Move each guard pair to the end of the argument list for later checks.
remaining=$#
while [ "$remaining" -gt 0 ]; do
    option=$1
    shift
    remaining=$((remaining - 1))
    case $option in
        --dry-run) dry_run=1; continue ;;
        --bin|--format2-bin|--root|--hat|--port|--guard|--guard-port) ;;
        *) usage ;;
    esac
    [ "$remaining" -gt 0 ] || usage
    value=$1
    shift
    remaining=$((remaining - 1))
    case $value in ''|--*) usage ;; esac
    case $option in
        --bin) bin=$value ;;
        --format2-bin) format2_bin=$value ;;
        --root) root=$value ;;
        --hat) hat=$value ;;
        --port) port=$(normalize_port "$value") || usage ;;
        --guard)
            case $value in /*) ;; *) value=./$value ;; esac
            set -- "$@" "$option" "$value"
            guards=$((guards + 1))
            ;;
        --guard-port)
            value=$(normalize_port "$value") || usage
            set -- "$@" "$option" "$value"
            guard_ports=$((guard_ports + 1))
            ;;
    esac
done

[ -n "$bin" ] && [ -n "$root" ] && [ -n "$hat" ] && [ -n "$port" ] || usage
case $bin in /*) ;; *) bin=./$bin ;; esac
if [ "$dry_run" -eq 0 ] || [ -e "$bin" ] || [ -L "$bin" ]; then
    [ -f "$bin" ] && [ -x "$bin" ] || usage
fi
case $format2_bin in
    ''|/*) ;;
    *) format2_bin=./$format2_bin ;;
esac
if [ "$dry_run" -eq 0 ] && [ -n "$format2_bin" ]; then
    [ -f "$format2_bin" ] && [ -x "$format2_bin" ] || refuse 'the format-2 binary is not executable'
fi
[ "$hat" != personal ] || refuse 'the personal hat is excluded'
base_dir=$(physical_directory .) || refuse 'could not resolve the working directory'
base_dir=${base_dir%??}
while [ "$root" != / ] && [ "${root%/}" != "$root" ]; do root=${root%/}; done
case $root in
    /*) ;;
    *) root=$base_dir/$root ;;
esac
[ ! -e "$root" ] && [ ! -L "$root" ] || refuse 'the root already exists'
parent=${root%/*}
parent=${parent:-/}
[ -d "$parent" ] && [ ! -L "$parent" ] || refuse 'the root parent must be an existing directory'
parent=$(physical_directory "$parent") || refuse 'could not resolve the root parent'
parent=${parent%??}
root=${parent%/}/${root##*/}
[ ! -e "$root" ] && [ ! -L "$root" ] || refuse 'the root already exists'
controller=$root/controller
work=$root/work
if [ "$dry_run" -eq 0 ] && { [ "$guards" -eq 0 ] || [ "$guard_ports" -eq 0 ]; }; then
    refuse 'a real run needs at least one --guard and one --guard-port'
fi

sockets=$(ss -ltnH) || refuse 'could not inspect listening ports'
if listening "$port" "$sockets"; then refuse 'the requested port is already listening'; fi
preflight_guards() {
    while [ "$#" -gt 0 ]; do
        case $1 in
            --guard)
                if [ -d "$2" ]; then
                    guard=$(physical_directory "$2") || refuse 'could not resolve a guard path'
                elif [ -e "$2" ]; then
                    guard=$(realpath -e -- "$2" && printf '.') || refuse 'could not resolve a guard path'
                elif [ "$dry_run" -eq 0 ]; then
                    refuse 'a guard path does not exist'
                else
                    guard=$(lexical_absolute "$2" && printf '.')
                fi
                guard=${guard%??}
                case $root/ in "${guard%/}/"*) refuse 'the root overlaps a guard path' ;; esac
                case $guard/ in "$root/"*) refuse 'the root overlaps a guard path' ;; esac
                ;;
            --guard-port)
                [ "$port" != "$2" ] || refuse 'the requested port is a guard port'
                if [ "$dry_run" -eq 0 ] && ! listening "$2" "$sockets"; then
                    refuse 'a guard port is not listening'
                fi
                ;;
        esac
        shift 2
    done
}
preflight_guards "$@"

note='note: start-launch-boundary moved to slice 4; this check needs no launch account.'
if [ "$dry_run" -eq 1 ]; then
    cat <<'DRY_RUN'
For each command, use the named actor's private config and state directories.
Use <root>/controller for the controller and <root>/work for all work files.
Prefix it with XDG_CONFIG_HOME=<work>/<actor>/config XDG_STATE_HOME=<work>/<actor>/state.
Save each command's JSON in <work>/steps/NN-<name>.json.
01 operator: controller configure --root <root>/controller --hat <hat> --origin https://127.0.0.1:<port> --listen 127.0.0.1:<port> --json
02 operator: controller run --root <root>/controller --json (background; wait up to 15 s for the port)
03 operator, lead, worker: install configure --origin <origin> --hat <hat> --machine live-check --trust-root-file <root>/controller/trust-root.crt --json
   Operator also passes --operator-bearer-file <root>/controller/operator.bearer.
04 operator, once per lead and worker: identity issue --max-registrations 1 --expires-in-seconds 600 --secret-out <work>/<actor>/registration.secret --json
05 lead and worker: identity register --registration-secret-file <work>/<actor>/registration.secret --provider claude_code --model generic-model --json
06 operator: project configure --project live-check --create --json
07 write the two-role export, then operator: governance plan --export-file <work>/export.json --json
   operator: governance publish --export-file <work>/export.json --digest <project digest> --expected-revision <revision> --json
08 lead: session join --conversation live-check-lead --project live-check --role lead --json
   operator: project configure --project live-check --approve-intent <lead intent> --role lead --json
   lead: session join --conversation live-check-lead --project live-check --role lead --json
   lead: governance acknowledge --conversation live-check-lead --intent <lead intent> --digest <lead digest> --json
09 worker: session join --conversation live-check-worker --project live-check --role worker --json
   worker: governance acknowledge --conversation live-check-worker --intent <worker intent> --digest <worker digest> --json
10 write <work>/body.txt, then lead: message send --conversation live-check-lead --kind question --to <worker session> --body-file <work>/body.txt --json
11 worker: message read --conversation live-check-worker --json
   worker: message ack --conversation live-check-worker --delivery <delivery> --json
12 lead and worker: session leave --conversation <actor conversation> --json
13 kill -TERM "$pid"; wait "$pid" (finish the controller run step)
14 operator, server stopped: controller migrate --root <root>/controller --plan --json (unchanged)
15 start the controller; operator: controller status --json (validate the response, no paths, all heartbeats fresh)
16 operator: controller snapshot --json; check its generation against status before and after
17 stop the controller; operator: controller compact --root <root>/controller --json (ok confirms digest equality; check file size)
18 operator: controller restore --root <root>/controller --snapshot <name> --json
   Repeat with --confirm <expected_digest> from the confirmation_required reply.
   Start the controller, then install configure as in step 03 with the new operator bearer.
   Issue one registration key as in step 04, then stop the controller.
19 validate every server stderr line as one JSON object and check for bearer or registration-key values.
DRY_RUN
    if [ -n "$format2_bin" ]; then
        cat <<'DRY_RUN'
For steps 20–33, use <root>/rollback/controller and <root>/rollback/work, the same port, and save JSON to <root>/rollback/work/steps/NN-<name>.json.
20 format 2: controller configure in the new rollback root
21 format 2: controller run (stop after step 25)
22 format 2: install operator, lead and worker; issue keys, register agents and create the project
23 format 2: plan and publish governance with assign, work and reconcile grants
24 format 2: join, approve and acknowledge the lead and join and acknowledge the worker
25 format 2: assign work and check the open obligation, pending delivery and effect key; stop
26 current format: controller migrate; verify the adjacent 2-to-3 and 3-to-4 steps and the format-2 snapshot
27 current format: controller run (stop after step 28)
28 current format: worker begins the same delivery; verify it is leased with the same effect key; stop
29 format 2: controller restore using the migration snapshot; preview and confirm
30 format 2: controller run (stop after step 33)
31 format 2: install the new operator bearer, register a fresh lead and join, approve and acknowledge it
32 format 2: verify the original stalled delivery and effect key and one matching delivery_stalled alert
33 format 2: reconcile under the fresh lead's authority; verify the delivery is pending again; stop
DRY_RUN
    fi
    cat <<'DRY_RUN'
Save controller stderr in <work>/controller.log and separate logs for the later runs.
Write <work>/evidence/guards.before and guards.after with recursive mode, type and SHA-256 evidence.
Write <work>/evidence/sockets.before and sockets.after with sorted listening sockets.
Compare the guard manifests and check that each guard port listens before and after the run.
DRY_RUN
    printf 'Would check %s guard path(s) and %s guard port(s).\n' "$guards" "$guard_ports"
    printf '%s\n' "$note"
    exit 0
fi

umask 077
mkdir -- "$root" || refuse 'could not create the scratch root'
mkdir -- "$controller" "$work" || refuse 'could not create the controller and work directories'
mkdir -- "$work/evidence" "$work/steps" "$work/operator" "$work/lead" "$work/worker" || refuse 'could not create the work subdirectories'
evidence=$work/evidence
pid=
before_ready=0

write_guards() {
    manifest=$1
    shift
    : > "$manifest" || return 1
    index=0
    while [ "$#" -gt 0 ]; do
        if [ "$1" = --guard ]; then
            index=$((index + 1))
            printf 'guard %s\n' "$index" >> "$manifest" || return 1
            LC_ALL=C find "$2" -exec sh -c '
                for path do
                    details=$(stat -c "%a %F %N" -- "$path") || exit 1
                    if [ ! -L "$path" ] && [ -f "$path" ]; then
                        digest=$(sha256sum < "$path") || exit 1
                        details="$details ${digest%% *}"
                    fi
                    printf "%s\n" "$details"
                done
            ' sh {} + > "$manifest.raw" || return 1
            LC_ALL=C sort "$manifest.raw" >> "$manifest" || return 1
        fi
        shift 2
    done
}

guard_section() {
    awk -v guard="guard $1" '
        /^guard [0-9]+$/ { selected = ($0 == guard); next }
        selected
    ' "$2"
}

cleanup() {
    status=$1
    shift
    trap - 0
    if [ -n "$pid" ]; then
        kill -TERM "$pid" 2>/dev/null || :
        wait "$pid" || :
    fi
    rm -f -- "$work/operator/bearers.before" "$work/lead/bearers.before" "$work/worker/bearers.before" || status=1
    if [ "$before_ready" -eq 1 ]; then
        guards_captured=0
        if write_guards "$evidence/guards.after" "$@"; then guards_captured=1; else status=1; fi
        if after_sockets=$(ss -ltnH); then
            printf '%s\n' "$after_sockets" | LC_ALL=C sort > "$evidence/sockets.after" || status=1
        else
            after_sockets=
            status=1
        fi
        same_guards=0
        if [ "$guards_captured" -eq 1 ] && cmp -s "$evidence/guards.before" "$evidence/guards.after"; then same_guards=1; fi
        index=0
        while [ "$#" -gt 0 ]; do
            case $1 in
                --guard)
                    index=$((index + 1))
                    if [ "$same_guards" -eq 1 ] ||
                        { [ "$guards_captured" -eq 1 ] &&
                            [ "$(guard_section "$index" "$evidence/guards.before")" = "$(guard_section "$index" "$evidence/guards.after")" ]; }; then
                        printf 'guard %s: unchanged\n' "$index"
                    else
                        printf 'guard %s: changed\n' "$index"
                        status=1
                    fi
                    ;;
                --guard-port)
                    if listening "$2" "$after_sockets"; then
                        printf 'guard-port %s: listening\n' "$2"
                    else
                        printf 'guard-port %s: missing\n' "$2"
                        status=1
                    fi
                    ;;
            esac
            shift 2
        done
        printf 'evidence: %s\n' "$evidence"
    fi
    printf '%s\n' "$note"
    exit "$status"
}

trap 'cleanup "$?" "$@"' 0
trap 'exit 1' HUP INT TERM
write_guards "$evidence/guards.before" "$@" || exit 1
printf '%s\n' "$sockets" | LC_ALL=C sort > "$evidence/sockets.before" || exit 1
before_ready=1

actor_cmd() {
    actor=$1
    shift
    XDG_CONFIG_HOME="$run_work/$actor/config" XDG_STATE_HOME="$run_work/$actor/state" "$bin" "$@" --json
}

report_step() {
    code=$(sed -n 's/^{"schema_version":1,"operation":"[^"]*","status":"[^"]*","code":"\([a-z_]*\)".*/\1/p' "$3")
    printf '%s %s: %s\n' "$1" "$2" "${code:-missing}"
    [ "$code" = "${4:-ok}" ]
}

capture_step() {
    step_number=$1 step_name=$2
    shift 2
    last_step=$run_work/steps/$step_number-$step_name.json
    command_status=0
    actor_cmd "$@" > "$last_step" 2>/dev/null || command_status=$?
}

step() {
    capture_step "$@"
    report_step "$step_number" "$step_name" "$last_step" && [ "$command_status" -eq 0 ] || exit 1
}

# The CLI emits compact, one-line JSON with fixed keys. Each pattern is
# scoped to the named response member and accepts only its contract value.
field() {
    field_value=$(sed -n "$1" "$last_step") || return 1
    if [ -z "$field_value" ]; then
        printf '%s %s: missing response value\n' "$step_number" "$step_name" >&2
        return 1
    fi
    printf '%s\n' "$field_value"
}

start_controller() {
    run_number=$1
    run_reply=$run_work/steps/$run_number-run.json
    XDG_CONFIG_HOME="$run_work/operator/config" XDG_STATE_HOME="$run_work/operator/state" \
        "$bin" controller run --root "$controller" --json > "$run_reply" 2> "$2" &
    pid=$!
    elapsed=0
    while :; do
        if ! kill -0 "$pid" 2>/dev/null || [ "$elapsed" -ge 15 ]; then
            report_step "$run_number" run "$run_reply" || :
            exit 1
        fi
        current_sockets=$(ss -ltnH) || exit 1
        if listening "$port" "$current_sockets"; then break; fi
        sleep 1
        elapsed=$((elapsed + 1))
    done
}

stop_controller() {
    stop_status=0
    kill -TERM "$pid" 2>/dev/null || stop_status=1
    wait "$pid" || stop_status=1
    pid=
    report_step "$run_number" run "$run_reply" && [ "$stop_status" -eq 0 ] || exit 1
}

install_actor() {
    install_number=$1 install_member=$2
    shift 2
    step "$install_number" "install-$install_member" "$install_member" install configure \
        --origin "$origin" --hat "$hat" --machine live-check --trust-root-file "$controller/trust-root.crt" "$@"
}

issue_registration() {
    step "$1" "issue-$2" operator identity issue --max-registrations 1 --expires-in-seconds 600 \
        --secret-out "$run_work/$2/registration.secret"
}

register_actor() {
    step "$1" "register-$2" "$2" identity register --registration-secret-file "$run_work/$2/registration.secret" \
        --provider claude_code --model generic-model
}

seed_members() {
    install_actor "$1" operator --operator-bearer-file "$controller/operator.bearer"
    for member in lead worker; do install_actor "$1" "$member"; done
    for member in lead worker; do issue_registration "$2" "$member"; done
    for member in lead worker; do register_actor "$3" "$member"; done
    step "$4" create-project operator project configure --project live-check --create
}

publish_policy() {
    cat > "$export_file" <<EXPORT
{
  "schema_version": 1,
  "source": {"name": "live-check", "revision": "1"},
  "project": "live-check",
  "roles": [
    {"role": "lead", "limit": 1, "capacity": 0, "needs_approval": true,
     "instructions": "Coordinate the live check.", "grants": [$2]},
    {"role": "worker", "limit": 1, "capacity": 1, "needs_approval": false,
     "instructions": "Receive the live-check message.", "grants": [$3]}
  ],
  "expiry": {
    "session_lease_seconds": 300, "heartbeat_seconds": 30, "retirement_seconds": 600,
    "observation_interval_seconds": 30, "handover_lease_seconds": 60,
    "join_intent_seconds": 120, "launch_join_seconds": 60, "stall_not_begun_seconds": 180
  }
}
EXPORT
    step "$1" plan operator governance plan --export-file "$export_file"
    project_digest=$(field 's/^.*"data":{[^}]*"project_digest":"\([0-9a-f]\{64\}\)".*/\1/p') || exit 1
    revision=$(field 's/^.*"data":{[^}]*"expected_revision":\([0-9][0-9]*\)[,}].*/\1/p') || exit 1
    step "$1" publish operator governance publish --export-file "$export_file" --digest "$project_digest" --expected-revision "$revision"
}

intent_pattern='s/^.*"data":{.*"intent":{[^}]*"id":"\(j-[a-z0-9]\{26\}\)".*/\1/p'
digest_pattern='s/^.*"data":{.*"policy":{"digest":"\([0-9a-f]\{64\}\)".*/\1/p'
session_pattern='s/^.*"data":{.*"session":{[^}]*"id":"\(s-[a-z0-9]\{26\}\)".*/\1/p'

join_lead() {
    join_number=$1 lead_actor=$2
    shift 2
    step "$join_number" lead-join "$lead_actor" session join --conversation live-check-lead --project live-check --role lead "$@"
    lead_intent=$(field "$intent_pattern") || exit 1
    step "$join_number" lead-approve operator project configure --project live-check --approve-intent "$lead_intent" --role lead
    step "$join_number" lead-policy "$lead_actor" session join --conversation live-check-lead --project live-check --role lead "$@"
    lead_intent=$(field "$intent_pattern") || exit 1
    lead_digest=$(field "$digest_pattern") || exit 1
    step "$join_number" lead-acknowledge "$lead_actor" governance acknowledge --conversation live-check-lead --intent "$lead_intent" --digest "$lead_digest"
}

join_worker() {
    join_number=$1
    shift
    step "$join_number" worker-join worker session join --conversation live-check-worker --project live-check --role worker "$@"
    worker_intent=$(field "$intent_pattern") || exit 1
    worker_digest=$(field "$digest_pattern") || exit 1
    step "$join_number" worker-acknowledge worker governance acknowledge --conversation live-check-worker --intent "$worker_intent" --digest "$worker_digest"
}

origin=https://127.0.0.1:$port
run_work=$work
export_file=$work/export.json
body_file=$work/body.txt
step 01 configure operator controller configure --root "$controller" --hat "$hat" --origin "$origin" --listen "127.0.0.1:$port"
start_controller 02 "$work/controller.log"
seed_members 03 04 05 06
publish_policy 07 '"send"' '"respond"'
join_lead 08 lead
join_worker 09
worker_session=$(field "$session_pattern") || exit 1

printf '%s\n' 'Can you acknowledge this live-check message?' > "$body_file"
step 10 send lead message send --conversation live-check-lead --kind question --to "$worker_session" --body-file "$body_file"
step 11 read worker message read --conversation live-check-worker
delivery=$(field 's/^.*"data":{.*"items":\[{.*"delivery":{[^}]*"id":"\(d-[a-z0-9]\{26\}\)".*/\1/p') || exit 1
step 11 ack worker message ack --conversation live-check-worker --delivery "$delivery"
# Keep the old values available for the final leak check, even after leave
# removes session bearers and install configure replaces the operator bearer.
for member in operator lead worker; do
    cp -- "$work/$member/config/agent-bus/bearers.json" "$work/$member/bearers.before"
done
step 12 leave-lead lead session leave --conversation live-check-lead
step 12 leave-worker worker session leave --conversation live-check-worker
stop_controller

capture_step 14 migrate-plan operator controller migrate --root "$controller" --plan
report_step 14 migrate-plan "$last_step" unchanged && [ "$command_status" -eq 0 ] || exit 1

status_is_public_and_fresh() {
    # The CLI validates the response shape. Allow the scope origin and the
    # contract's owner/family names in the otherwise path-free status reply.
    awk -v origin="$origin" '
        {
            if (!match($0, /"components":\[[^]]*\]/)) exit 1
            beats = substr($0, RSTART, RLENGTH)
            if (gsub(/"state":"fresh"/, "", beats) != 3 || beats ~ /"state":/) exit 1
            previous = ""
            while (match($0, /"([^"\\]|\\.)*"/)) {
                value = substr($0, RSTART + 1, RLENGTH - 2)
                if (value ~ /[\/\\]/ &&
                    !(previous == "origin" && value == origin) &&
                    !(previous == "name" && value ~ /^[a-z_]+\/[a-z_]+$/)) exit 1
                previous = value
                $0 = substr($0, RSTART + RLENGTH)
            }
        }
        END { if (NR != 1) exit 1 }
    ' "$1"
}

start_controller 15 "$work/controller-status.log"
elapsed=0
while :; do
    step 15 status operator controller status
    if status_is_public_and_fresh "$last_step"; then break; fi
    [ "$elapsed" -lt 15 ] || refuse 'status named a path or did not report fresh heartbeats'
    sleep 1
    elapsed=$((elapsed + 1))
done
generation_pattern='s/^.*"store":{[^}]*"generation":\([0-9][0-9]*\)[,}].*/\1/p'
generation=$(field "$generation_pattern") || exit 1

step 16 snapshot operator controller snapshot
snapshot=$(field 's/^.*"snapshot":"\(store-f[0-9][0-9]*-g[0-9][0-9]*-[0-9a-f]\{12\}\.db\)".*/\1/p') || exit 1
snapshot_generation=$(field 's/^.*"manifest":{[^}]*"generation":\([0-9][0-9]*\)[,}].*/\1/p') || exit 1
step 16 status-after-snapshot operator controller status
after_generation=$(field "$generation_pattern") || exit 1
[ "$snapshot_generation" = "$generation" ] && [ "$after_generation" = "$generation" ] ||
    refuse 'the snapshot generation did not match status before and after'
stop_controller

bytes_before=$(stat -c '%s' -- "$controller/store.db") || exit 1
step 17 compact operator controller compact --root "$controller"
bytes_after=$(stat -c '%s' -- "$controller/store.db") || exit 1
[ "$bytes_after" -le "$bytes_before" ] || refuse 'compaction enlarged the database'
# Compact returns ok only after comparing the strictly reopened digest with
# the original logical digest. Retain that checked digest in the reply.
field 's/^.*"data":{[^}]*"digest":"\([0-9a-f]\{64\}\)".*/\1/p' > "$evidence/compact.digest" || exit 1

restore_controller() {
    capture_step "$1" restore-preview operator controller restore --root "$controller" --snapshot "$2"
    report_step "$1" restore-preview "$last_step" confirmation_required && [ "$command_status" -eq 2 ] || exit 1
    confirm=$(field 's/^.*"data":{[^}]*"expected_digest":"\([0-9a-f]\{64\}\)".*/\1/p') || exit 1
    step "$1" restore operator controller restore --root "$controller" --snapshot "$2" --confirm "$confirm"
}

restore_controller 18 "$snapshot"
start_controller 18 "$work/controller-restored.log"
install_actor 18 operator --operator-bearer-file "$controller/operator.bearer"
step 18 issue operator identity issue --max-registrations 1 --expires-in-seconds 600 \
    --secret-out "$work/operator/restored-registration.secret"
stop_controller

check_logs() {
    LC_ALL=C awk '
        BEGIN {
            string = "\"([^\"\\\\[:cntrl:]]|\\\\([\"\\\\/bfnrt]|u[0-9a-fA-F][0-9a-fA-F][0-9a-fA-F][0-9a-fA-F]))*\""
            number = "-?(0|[1-9][0-9]*)([.][0-9]+)?([eE][+-]?[0-9]+)?"
            member = string "[ \t]*:[ \t]*(" string "|" number "|true|false|null)"
            object = "^[ \t]*[{][ \t]*(" member "([ \t]*,[ \t]*" member ")*)?[ \t]*[}][ \t]*$"
            # Also catch credentials generated and discarded between captures.
            token = ""
            for (i = 0; i < 43; i++) token = token "[A-Za-z0-9_-]"
            for (i = 1; i <= 7; i++) {
                captured = 0
                while ((read_status = (getline secret < ARGV[i])) > 0) {
                    if (i <= 3) {
                        while (match(secret, /"bearer":"[A-Za-z0-9_-]+"/)) {
                            secrets[substr(secret, RSTART + 10, RLENGTH - 11)] = 1
                            secret = substr(secret, RSTART + RLENGTH)
                            captured++
                        }
                    } else {
                        if (length(secret) != 43 || secret ~ /[^A-Za-z0-9_-]/) exit 1
                        secrets[secret] = 1
                        captured++
                    }
                }
                if (read_status < 0 || !captured) exit 1
                close(ARGV[i])
                delete ARGV[i]
            }
        }
        $0 !~ object { exit 1 }
        { for (secret in secrets) if (index($0, secret)) exit 1 }
        $0 ~ token { exit 1 }
    ' "$work/operator/bearers.before" "$work/lead/bearers.before" "$work/worker/bearers.before" \
        "$controller/operator.bearer" "$work/lead/registration.secret" \
        "$work/worker/registration.secret" "$work/operator/restored-registration.secret" \
        "$work/controller.log" "$work/controller-status.log" "$work/controller-restored.log"
}
check_logs || refuse 'server stderr contained invalid structured logs or credential material'
printf '%s\n' '19 structured logs: ok' > "$evidence/structured-logs"
printf '%s\n' '19 structured logs: ok'

assert_rollback_delivery() {
    state=$(field 's/^.*"'"$1"'"[^}]*"consumption":"\([a-z_]*\)".*/\1/p') || exit 1
    actual_delivery=$(field 's/^.*"'"$1"'".*"id":"\(d-[a-z0-9]\{26\}\)".*/\1/p') || exit 1
    actual_key=$(field 's/^.*"'"$1"'"[^}]*"effect_key":"\([0-9a-f]\{64\}\)".*/\1/p') || exit 1
    [ "$state" = "$2" ] && [ "$actual_delivery" = "$delivery" ] && [ "$actual_key" = "$effect_key" ] ||
        refuse "the rollback delivery did not keep its ID and effect key in state $2"
}

if [ -n "$format2_bin" ]; then
    format3_bin=$bin
    bin=$format2_bin
    controller=$root/rollback/controller
    run_work=$root/rollback/work
    export_file=$run_work/export.json
    body_file=$run_work/body.txt
    mkdir -- "$root/rollback" "$controller" "$run_work"
    mkdir -- "$run_work/steps" "$run_work/operator" "$run_work/lead" "$run_work/worker" "$run_work/restored-lead"

    step 20 configure operator controller configure --root "$controller" --hat "$hat" --origin "$origin" --listen "127.0.0.1:$port"
    start_controller 21 "$run_work/controller-format2.log"
    seed_members 22 22 22 22
    publish_policy 23 '"assign","reconcile"' '"work"'
    join_lead 24 lead --workspace-ref live-check-rollback
    lead_session=$(field "$session_pattern") || exit 1
    join_worker 24 --workspace-ref live-check-rollback
    worker_session=$(field "$session_pattern") || exit 1
    printf '%s\n' 'Example rollback rehearsal assignment.' > "$body_file"
    step 25 assign lead work assign --conversation live-check-lead --assignee "$worker_session" \
        --subject 'Example rollback rehearsal' --body-file "$body_file" --allow-not-wake-ready
    request=$(field 's/^.*"data":{.*"message":{[^}]*"id":"\(m-[a-z0-9]\{26\}\)".*/\1/p') || exit 1
    delivery=$(field 's/^.*"data":{.*"delivery":{[^}]*"id":"\(d-[a-z0-9]\{26\}\)".*/\1/p') || exit 1
    field 's/^.*"obligation":{.*"state":"\(open\)".*/\1/p' > /dev/null || exit 1
    step 25 pending-delivery operator message delivery --message "$request"
    effect_key=$(field 's/^.*"deliveries":\[{[^}]*"effect_key":"\([0-9a-f]\{64\}\)".*/\1/p') || exit 1
    assert_rollback_delivery deliveries pending
    stop_controller

    bin=$format3_bin
    step 26 migrate operator controller migrate --root "$controller"
    field 's/^.*"from_version":2,"to_version":4,"steps":\[\({[^}]*"from":2,"to":3,[^}]*},{[^}]*"from":3,"to":4,[^}]*}\)\].*/\1/p' > /dev/null || exit 1
    snapshot=$(field 's/^.*"snapshot":".*\/\(store-f2-g[0-9][0-9]*-[0-9a-f]\{12\}\.db\)".*/\1/p') || exit 1
    [ -f "$controller/snapshots/$snapshot" ] && [ -f "$controller/snapshots/$snapshot.manifest.json" ] ||
        refuse 'migration did not publish the format-2 snapshot and manifest'
    start_controller 27 "$run_work/controller-format3.log"
    step 28 begin worker work begin --conversation live-check-worker --delivery "$delivery"
    assert_rollback_delivery delivery leased
    stop_controller

    bin=$format2_bin
    restore_controller 29 "$snapshot"
    start_controller 30 "$run_work/controller-restored.log"
    install_actor 31 operator --operator-bearer-file "$controller/operator.bearer"
    install_actor 31 restored-lead
    issue_registration 31 restored-lead
    register_actor 31 restored-lead
    join_lead 31 restored-lead --workspace-ref live-check-rollback
    restored_lead=$(field "$session_pattern") || exit 1
    [ "$restored_lead" != "$lead_session" ] || refuse 'rollback reused the retired lead session'

    step 32 stalled-delivery operator message delivery --message "$request"
    assert_rollback_delivery deliveries stalled
    step 32 stalled-alert restored-lead message read --conversation live-check-lead
    awk -v delivery="$delivery" -v request="$request" '
        {
            while (match($0, /"alert":[{][^}]*[}]/)) {
                alert = substr($0, RSTART, RLENGTH)
                $0 = substr($0, RSTART + RLENGTH)
                if (!index(alert, "\"rule\":\"delivery_stalled\"")) continue
                count++
                if (!index(alert, "\"delivery\":\"" delivery "\"") ||
                    !index(alert, "\"request\":\"" request "\"")) wrong = 1
            }
        }
        END { exit !(NR == 1 && count == 1 && !wrong) }
    ' "$last_step" || refuse 'rollback did not deliver exactly one matching delivery_stalled alert'
    step 33 reconcile restored-lead message reconcile --conversation live-check-lead --delivery "$delivery" \
        --facet consumption --outcome safe_to_retry --evidence destination_absent --effect-key "$effect_key"
    assert_rollback_delivery delivery pending
    stop_controller
fi
