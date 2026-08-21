generate:
	cd supervisor && go generate ./

runSupervisor:
	$(MAKE) generate && cd supervisor && go run ./cmd/server
