@phase-1 @linux
Feature: Foreground failures retain owned cleanup authority
  Slice-10 review regressions exercise the real command against a local HTTP
  engine fixture through test-only cmd assemblies. Their syscall seam supplies
  the fixture's simulated mounted identity; deadline and trailing-output cases
  also shorten budgets and observe drain barriers. They prove
  controller decisions, not native signal delivery
  or isolation; slice-12 and slice-14 retain their CI runtime proof obligations.
  Use the existing SDK and standard-library signal/stream support, with no dependency.
  Forward the first SIGINT or SIGTERM once, allow 10 seconds, then SIGKILL.
  Repeated signals do not interrupt the 30-second owned teardown budget.
  An observed worker exit wins over cancellation when cleanup and streams succeed.
  Cancellation is reported separately with the first signal; an unknown result
  retains the signal-derived wrapper status.
  Observed exit drains trailing output within the uncanceled teardown budget,
  including after interruption. A worker may exit without consuming all stdin;
  a closed engine input connection must not hide its observed exit or output.
  This also holds after the 120-second startup deadline; exit reconciliation
  has a fresh 10-second budget bound to the original protected session and daemon.
  Host input read failures and output forwarding failures still fail execution.
  Launch still requires fresh checkout identity. Removal requires protected
  session/snapshot, current host user, original daemon and full resource identity,
  independently of later changes to the writable checkout.
  A host interrupt never replaces a classified launch or wait refusal. Before
  owned launch, host signals retain their normal abort behavior: preflight must
  stop without publishing a snapshot or starting a worker.

  # Slice-12 replaces OS signal death with the typed 130/143 cancellation result.
  # The held-inspection barrier, prompt abort and absence of effects remain.
  @smoke
  @slice-10 @ID-OFFLINE-24
  Scenario Outline: Host signals abort preflight before snapshot publication
    Given an approval checkout and isolated host state
    And a seeded matching approval at generation "1"
    And the run preflight is held at fresh image inspection
    When the run receives "<signal>" during preflight
    Then preflight reports cancellation and aborts before release without a snapshot or worker

    Examples:
      | signal  |
      | SIGINT  |
      | SIGTERM |
