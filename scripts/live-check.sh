#!/bin/sh
set -eu

usage() {
    printf '%s\n' 'usage: live-check.sh --bin PATH --root DIR --hat NAME --port N [--guard PATH]... [--guard-port P]... [--dry-run]' >&2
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

bin= root= hat= port= dry_run=0 guards=0 guard_ports=0
# Move each guard pair to the end of the argument list for later checks.
remaining=$#
while [ "$remaining" -gt 0 ]; do
    option=$1
    shift
    remaining=$((remaining - 1))
    case $option in
        --dry-run) dry_run=1; continue ;;
        --bin|--root|--hat|--port|--guard|--guard-port) ;;
        *) usage ;;
    esac
    [ "$remaining" -gt 0 ] || usage
    value=$1
    shift
    remaining=$((remaining - 1))
    case $value in ''|--*) usage ;; esac
    case $option in
        --bin) bin=$value ;;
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
[ -f "$bin" ] && [ -x "$bin" ] || usage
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
   operator: project configure --project live-check --approve-intent <lead intent> --json
   lead: session join --conversation live-check-lead --project live-check --role lead --json
   lead: governance acknowledge --conversation live-check-lead --intent <lead intent> --digest <lead digest> --json
09 worker: session join --conversation live-check-worker --project live-check --role worker --json
   worker: governance acknowledge --conversation live-check-worker --intent <worker intent> --digest <worker digest> --json
10 write <work>/body.txt, then lead: message send --conversation live-check-lead --kind question --to <worker session> --body-file <work>/body.txt --json
11 worker: message read --conversation live-check-worker --json
   worker: message ack --conversation live-check-worker --delivery <delivery> --json
12 lead and worker: session leave --conversation <actor conversation> --json
13 kill -TERM "$pid"; wait "$pid" (finish the controller run step)
Save controller stderr in <work>/controller.log.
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
    XDG_CONFIG_HOME="$work/$actor/config" XDG_STATE_HOME="$work/$actor/state" "$bin" "$@" --json
}

report_step() {
    code=$(sed -n 's/^{"schema_version":1,"operation":"[^"]*","status":"[^"]*","code":"\([a-z_]*\)".*/\1/p' "$3")
    printf '%s %s: %s\n' "$1" "$2" "${code:-missing}"
    [ "$code" = ok ]
}

step() {
    step_number=$1 step_name=$2
    shift 2
    last_step=$work/steps/$step_number-$step_name.json
    command_status=0
    actor_cmd "$@" > "$last_step" 2>/dev/null || command_status=$?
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

origin=https://127.0.0.1:$port
export_file=$work/export.json
body_file=$work/body.txt
step 01 configure operator controller configure --root "$controller" --hat "$hat" --origin "$origin" --listen "127.0.0.1:$port"
run_reply=$work/steps/02-run.json
XDG_CONFIG_HOME="$work/operator/config" XDG_STATE_HOME="$work/operator/state" \
    "$bin" controller run --root "$controller" --json > "$run_reply" 2> "$work/controller.log" &
pid=$!
elapsed=0
while :; do
    if ! kill -0 "$pid" 2>/dev/null || [ "$elapsed" -ge 15 ]; then
        report_step 02 run "$run_reply" || :
        exit 1
    fi
    current_sockets=$(ss -ltnH) || exit 1
    if listening "$port" "$current_sockets"; then break; fi
    sleep 1
    elapsed=$((elapsed + 1))
done

step 03 install-operator operator install configure --origin "$origin" --hat "$hat" --machine live-check \
    --trust-root-file "$controller/trust-root.crt" --operator-bearer-file "$controller/operator.bearer"
for member in lead worker; do
    step 03 "install-$member" "$member" install configure --origin "$origin" --hat "$hat" --machine live-check \
        --trust-root-file "$controller/trust-root.crt"
done
for member in lead worker; do
    step 04 "issue-$member" operator identity issue --max-registrations 1 --expires-in-seconds 600 \
        --secret-out "$work/$member/registration.secret"
done
for member in lead worker; do
    step 05 "register-$member" "$member" identity register --registration-secret-file "$work/$member/registration.secret" \
        --provider claude_code --model generic-model
done
step 06 create-project operator project configure --project live-check --create

cat > "$export_file" <<'EXPORT'
{
  "schema_version": 1,
  "source": {"name": "live-check", "revision": "1"},
  "project": "live-check",
  "roles": [
    {"role": "lead", "limit": 1, "capacity": 0, "needs_approval": true,
     "instructions": "Coordinate the live check.", "grants": ["send"]},
    {"role": "worker", "limit": 1, "capacity": 1, "needs_approval": false,
     "instructions": "Receive the live-check message.", "grants": ["respond"]}
  ],
  "expiry": {
    "session_lease_seconds": 300, "heartbeat_seconds": 30, "retirement_seconds": 600,
    "observation_interval_seconds": 30, "handover_lease_seconds": 60,
    "join_intent_seconds": 120, "launch_join_seconds": 60, "stall_not_begun_seconds": 180
  }
}
EXPORT
step 07 plan operator governance plan --export-file "$export_file"
project_digest=$(field 's/^.*"data":{[^}]*"project_digest":"\([0-9a-f]\{64\}\)".*/\1/p') || exit 1
revision=$(field 's/^.*"data":{[^}]*"expected_revision":\([0-9][0-9]*\)[,}].*/\1/p') || exit 1
step 07 publish operator governance publish --export-file "$export_file" --digest "$project_digest" --expected-revision "$revision"

intent_pattern='s/^.*"data":{.*"intent":{[^}]*"id":"\(j-[a-z0-9]\{26\}\)".*/\1/p'
digest_pattern='s/^.*"data":{.*"policy":{"digest":"\([0-9a-f]\{64\}\)".*/\1/p'
step 08 lead-join lead session join --conversation live-check-lead --project live-check --role lead
lead_intent=$(field "$intent_pattern") || exit 1
step 08 lead-approve operator project configure --project live-check --approve-intent "$lead_intent"
step 08 lead-policy lead session join --conversation live-check-lead --project live-check --role lead
lead_intent=$(field "$intent_pattern") || exit 1
lead_digest=$(field "$digest_pattern") || exit 1
step 08 lead-acknowledge lead governance acknowledge --conversation live-check-lead --intent "$lead_intent" --digest "$lead_digest"
step 09 worker-join worker session join --conversation live-check-worker --project live-check --role worker
worker_intent=$(field "$intent_pattern") || exit 1
worker_digest=$(field "$digest_pattern") || exit 1
step 09 worker-acknowledge worker governance acknowledge --conversation live-check-worker --intent "$worker_intent" --digest "$worker_digest"
worker_session=$(field 's/^.*"data":{.*"session":{[^}]*"id":"\(s-[a-z0-9]\{26\}\)".*/\1/p') || exit 1

printf '%s\n' 'Can you acknowledge this live-check message?' > "$body_file"
step 10 send lead message send --conversation live-check-lead --kind question --to "$worker_session" --body-file "$body_file"
step 11 read worker message read --conversation live-check-worker
delivery=$(field 's/^.*"data":{.*"items":\[{.*"delivery":{[^}]*"id":"\(d-[a-z0-9]\{26\}\)".*/\1/p') || exit 1
step 11 ack worker message ack --conversation live-check-worker --delivery "$delivery"
step 12 leave-lead lead session leave --conversation live-check-lead
step 12 leave-worker worker session leave --conversation live-check-worker
stop_status=0
kill -TERM "$pid" 2>/dev/null || stop_status=1
wait "$pid" || stop_status=1
pid=
report_step 02 run "$run_reply" && [ "$stop_status" -eq 0 ] || exit 1
