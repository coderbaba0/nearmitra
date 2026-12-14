# Maximum fragmented MCP input

This is the exact P7 finite diagnostic probe, preserved byte-for-byte at
`testdata/fragment_probe_test.go`. It requires approved Go 1.26.12, an explicitly
owned evidence directory and a declared normal/race measurement mode. It is
invoked as a named test file by `python scripts/ci/validate.py benchmark`.

Set `NEARMITRA_CI_MODE=race` for the race measurement. Both modes are mandatory
in the manual benchmark workflow and final migration validation. The probe
retains the exact 16 MiB frame, 4 KiB fragmentation, overflow, Ping and actual
decoder-retirement checks. The original Go 1.27.5 failure remains historical.

The diagnostic lives in testdata because ordinary minimum-Go regression runs
must not accidentally execute a measurement that explicitly requires a different
compiler and evidence owner. No probe case is skipped or reduced by its dedicated
runner. Runtime/SDK bounds and concurrency cases remain in their owning packages
and run in regular regression/race suites.
