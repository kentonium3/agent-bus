# #338 renumber 8 -> 9 at integration onto #354 (from WP03 Opus review, 2026-12-24)
Code/schema/testdata:
1. internal/storage/format.go:11 CurrentFormat = 8
2. internal/storage/migrate/frozen.go:39-43 format8 var + frozenFamilies slot; format8Changes name/comment :490-493
3. internal/storage/migrate/step8.go (file name + Register(Step{From:7,To:8,Name:"format-8"}))
4. internal/storage/migrate/step8_test.go (file name; adoptSource = 7 -> 8)
5. docs/design/slice-1-contracts/schemas/store/storage-meta.schema.json:58 const 8
6. internal/contracttest/run/testdata/twopartpkg/schemas/store/storage-meta.schema.json const 8
7. internal/contracttest/run/testdata/stubtarget/store.go:44 format_version = 8
Comments: membership/api.go:238, shapes.go:134 ("Store format 8 (D122)"); buildgate/gates_test.go:34,:37
Regenerate: contracttest/gates/testdata/freeze-rows.txt (D122 hash), slice4b-contract-pins.txt
Docs/vectors: byte-for-byte from #354 bdf8e617 -> #354 owns format-8 lines; #338 must ADD 8->9 step entries on top (slice-1 store-migrate/store-reopen/contract-tests; slice-5 migrate-report/contract-tests; slice-6 12 install-* + service.json). st-newer-format-3 -> 10. in-rollback-store-written generation fix also goes to #354.
Take #354's migrate.go admin_settings fix; drop ours. b02ec0dd comes in with #354.
