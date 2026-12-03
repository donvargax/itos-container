# Repository map

- Doctor's Engine API fixtures and request journal are in
  `features/doctor_engine_test.go`; native CI observations and the read-only
  forwarding recorder are in `features/doctor_runtime_test.go`. Product-reporting
  steps are in `features/doctor_product_test.go`. Select doctor cases with
  `go test ./features -run '^TestFeatures$' -scenarios='^@ID-DOCTOR-<number>$'`;
  real-engine cases run only in CI.
