Golden vectors for tigr_serial come from go.bug.st/serial v1.8.0 (BSD-3-Clause).
To regenerate: copy the module (go mod download go.bug.st/serial@v1.8.0) to a scratch folder, then

  golden_linux_test.go                 -> <module>/golden_linux_test.go
  golden_windows_test.go               -> <module>/golden_windows_test.go
  enumerator_golden_windows_test.go    -> <module>/enumerator/golden_windows_test.go

and run (the files hold package-internal tests, so they must sit inside the package):

  Windows:  set GOLDEN_OUT=...\golden_windows.txt ; go test -run TestGolden -count=1 .
            set GOLDEN_OUT=...\golden_enum.txt ; go test -run TestGolden -count=1 ./enumerator
  Linux:    GOOS=linux go test -c -o golden_linux.test . ; GOLDEN_OUT=golden_linux.txt ./golden_linux.test -test.run TestGolden

The three output files are the tests/golden_*.txt used by tests/test_serial_core.tg.