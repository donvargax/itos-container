@phase-1
Feature: A cached worker image is pinned by its image ID, not by a registry digest
  Doctor no longer requires the image's RepoDigests to attest the requested
  repository digest. A locally built image has no RepoDigests, so it can be pinned
  by writing its image ID after its name in devcontainer.json
  (worker@sha256:<image ID>). Doctor looks it up by that ID only when the engine
  answers the reference with not found. The approval's image ID stays the pin:
  approval binds the ID doctor reports, and run creates the worker from that ID
  and refuses another (internal/engine/session/docker/run.go). This drops a
  refusal and adds no guard.

  # Authority: the refusal review, accepted by the owner 2026-12-02 (docs/charter.md,
  # "Refusal review, accepted 2026-12-02"; docs/decisions/STANDING.md:18), drops
  # doctor.image.digest (ID-DOCTOR-16, internal/engine/readiness/domain/image.go:37-42).
  # The person settled the lookup on 2026-12-03, in answer to a hold on slice-75: keep
  # the two-step lookup. Doctor resolves the manifest's reference first. Only when the
  # engine answers that reference with not found does it look the image up by the
  # reference's own digest, read as an image ID. An image ID is content-addressed, so
  # it pins as exactly as a repository digest does, and the manifest field stays
  # digest-pinned. No threat model is needed. Removing the throwaway registry from the
  # CI e2e job and the smoke run is a follow-up item, not part of slice-75.
  #
  # Why these scenarios are here and not in doctor.feature: TestDoctorStepDefinitions
  # (features/doctor_harness_test.go) needs exactly one definition for every step of
  # doctor.feature, @wip included, so a spec-only commit of new steps there turns
  # `go test ./features` red (see the registry's p2-harness-lists-undefined-wip-steps,
  # and slice-42, which used sockets.feature for the same reason). Once that check
  # skips or selects @wip pickles, these may move beside ID-DOCTOR-15/16. A live
  # scenario here needs one of this file's scenarios tagged @smoke (pick
  # ID-IMAGEPIN-02, the image-ID path), or the scenarios move into doctor.feature
  # in the fix commit. Either is the implementer's choice.
  #
  # The rule, in full:
  # - The worker image's readiness no longer reads RepoDigests at all. Every other
  #   worker-image check in internal/engine/readiness/domain/inspect.go stays
  #   unchanged, whichever lookup found the image, and none is added. Today those
  #   are exactly four: a valid sha256 image ID, Config present, the Linux amd64
  #   platform, and the devcontainer.metadata label through slice-2's validator.
  #   The image's user and declared volumes stay unchecked for the worker, as today
  #   (ID-DOCTOR-29; TestImageUserDoesNotSelectWorkerIdentity).
  # - Lookup order. Inspect the manifest's reference exactly as today. If, and only
  #   if, the engine answers it with not found (the adapter's port.ImageMissing),
  #   inspect once more by "sha256:<the reference's 64 hex digits>". Any other answer
  #   to the first lookup (found, HTTP 500, malformed, timeout, engine change) never
  #   triggers the second. If the second also answers not found, the problem is
  #   doctor.image.missing, exit 3, subject the manifest's reference, as today. Any
  #   other failure of the second lookup keeps today's classification for an image
  #   inspection (doctor.image.inspect 75, doctor.engine.timeout 75, and so on).
  # - Both lookups are read-only inspections with no query string, inside the
  #   existing whole-inspection budget, with no retry, pull, registry lookup, tag
  #   fallback, build or load. The engine-change recheck covers whichever lookup
  #   answered.
  # - inspection.image.reference stays the manifest's original reference text;
  #   inspection.image.id is the Id the engine returned, as today. Doctor adds no
  #   comparison of that Id with the reference's digest: the engine is the person's
  #   own, and approval and run bind whatever ID doctor reports.
  # - approve and run's preflight share this inspection (internal/engine/readiness),
  #   so they gain the same lookup and lose the same refusal. Nothing else changes in
  #   approval or run.
  # - The egress proxy image is out of scope. inspectProxy
  #   (internal/engine/readiness/domain/egress.go) reuses imageIssues today; it keeps
  #   its RepoDigests comparison under doctor.egress-image and gets no ID lookup. The
  #   proxy is a product-pinned reference pulled from a registry, so it always
  #   carries RepoDigests. port.ImageDigest and its doctor.image.digest diagnostic go
  #   away once nothing emits them.
  #
  # Live scenarios the fix commit changes, as only a feat or fix may
  # (itos.yaml, scenario-moves): ID-DOCTOR-16 is retired, replaced by ID-IMAGEPIN-01.
  # ID-DOCTOR-19 is retired, replaced by ID-IMAGEPIN-05. ID-RUN-11's row "image
  # attests a different digest | doctor.image.digest" is removed. The ID-DOCTOR-30
  # comment's "Require the requested RepoDigest" sentence is amended. Also update
  # docs/CONFIG.md's manifest `image` row to say the digest may be a locally built
  # image's ID, and the readiness domain's unit tests. ID-DOCTOR-15 and ID-DOCTOR-24
  # stay as written. Their journals now hold a second, ID inspection, which the
  # widened journal allowlist below admits.
  #
  # Steps. Existing, reused unchanged: "a doctor checkout", "a local Engine API
  # fixture with image RepoDigests ...", "a local Engine API fixture returning
  # image-not-found for the requested digest", "a local Engine API fixture with the
  # wrong image digest and platform linux/arm64", "the inspected image
  # devcontainer.metadata label is:", "itos-container runs with ...", "its JSON
  # inspection identifies the checkout, selected engine and requested cached image",
  # "its JSON value at ... is:", "its JSON output has a doctor problem ...", "the
  # problem identifies the requested image reference", "its JSON output reports an
  # inspected image metadata problem at ...", "its JSON inspection is not ready",
  # "the Engine API journal contains only ping, version, info and the requested image
  # inspection", "no engine mutation or image acquisition was attempted" and "the
  # checkout and host control state are unchanged".
  #
  # New, for the implementer to define:
  # - "the doctor manifest pins the image name "<name>" at the fixture image ID"
  #   writes manifest.image "<name>@" + the fixture image ID (doctorImageID,
  #   sha256:<64 b's>) and sets the expected reference to that text, exactly as
  #   doctorImageName does for the a's digest. A Given: it only writes the checkout.
  # - "a local Engine API fixture that knows the image only by its ID" starts the
  #   ordinary local fixture. Its answer to /images/<manifest reference>/json is 404,
  #   and to /images/<fixture image ID>/json it serves the fixture's image with
  #   RepoDigests [] and RepoTags ["worker:latest"]. It is the same mutable image map
  #   the other image Givens edit, so "the inspected image ..." steps apply to it.
  #   Every other image path answers 404. A Given: it only configures the fake.
  # - "the Engine API journal holds the reference inspection answered not found, then
  #   one inspection by the image ID" reads the journal. It requires ping, version
  #   and info, exactly one GET of the reference's inspection, answered 404, and after
  #   it exactly one GET of /images/sha256:<the reference's digest>/json, both with an
  #   empty query. No other image path is allowed.
  # - "its JSON problems are exactly "<rule>" with exit <n>" checks the same full
  #   problem envelope as "its JSON output has a doctor problem", and also that it is
  #   the only problem.
  # - Widen the existing journal allowlist (doctorAllowedRequest, and the run
  #   preflight and native recorder allowlists ID-RUN-11 and ID-DOCTOR-24 use). It
  #   admits GET /images/sha256:<the reference's digest>/json, with an empty query,
  #   only after the same invocation's inspection of the reference was answered 404.
  #   Otherwise that path stays forbidden, so ID-IMAGEPIN-01's journal step still
  #   proves that no ID lookup follows a found reference.
  #
  # Red first: commit the step definitions in a test commit with these scenarios
  # still @wip, run them locally with @wip lifted, and record each failing at the
  # Then named in its comment. None is @engine. The implementer may commit freely in
  # its workspace; the host makes the landing commits.

  # Fails today at "its JSON inspection identifies ...": doctor reports
  # doctor.image.digest with exit 1. The journal step also proves no ID lookup
  # follows a reference the engine found.
  @slice-75 @ID-IMAGEPIN-01 @local-engine-fixture
  Scenario Outline: Accept an image the engine finds by its reference, whatever its RepoDigests hold
    Given a doctor checkout
    And a local Engine API fixture with image RepoDigests "<digests>"
    When itos-container runs with "doctor --json"
    Then its JSON inspection identifies the checkout, selected engine and requested cached image
    And the Engine API journal contains only ping, version, info and the requested image inspection
    And the checkout and host control state are unchanged

    Examples:
      | digests                                              |
      | empty                                                |
      | same repository with a different digest               |
      | same digest under a different repository only         |
      | image config ID instead of the requested RepoDigest   |

  # The locally built image: no RepoDigests, known to the engine by tag and ID only.
  # Fails today at "its JSON inspection identifies ...": doctor stops at
  # doctor.image.missing with exit 3 and never looks the ID up.
  # Smoke: a locally built image is found by the image ID written after its name, without any
  # RepoDigests
  @smoke
  @slice-75 @ID-IMAGEPIN-02 @local-engine-fixture
  Scenario: Find a locally built image by the image ID written after its name
    Given a doctor checkout
    And the doctor manifest pins the image name "worker" at the fixture image ID
    And a local Engine API fixture that knows the image only by its ID
    When itos-container runs with "doctor --json"
    Then its JSON inspection identifies the checkout, selected engine and requested cached image
    And its JSON value at "/manifest/image_metadata" is:
      """
      {"checked":true,"present":false,"unused":[]}
      """
    And the Engine API journal holds the reference inspection answered not found, then one inspection by the image ID
    And no engine mutation or image acquisition was attempted
    And the checkout and host control state are unchanged

  # Fails today at "the Engine API journal holds ...": the problem is already
  # doctor.image.missing, but doctor makes no inspection by the image ID.
  @slice-75 @ID-IMAGEPIN-03 @local-engine-fixture
  Scenario: Report an image missing under both its reference and its ID without acquiring it
    Given a doctor checkout
    And the doctor manifest pins the image name "worker" at the fixture image ID
    And a local Engine API fixture returning image-not-found for the requested digest
    When itos-container runs with "doctor --json"
    Then its JSON output has a doctor problem "doctor.image.missing" with exit 3
    And the problem identifies the requested image reference
    And the Engine API journal holds the reference inspection answered not found, then one inspection by the image ID
    And no engine mutation or image acquisition was attempted

  # An image found by its ID passes through the same checks as one found by its
  # reference; the metadata label is the one these steps can show without engine
  # changes. Fails today at "its JSON output reports an inspected image metadata
  # problem ...": doctor stops at doctor.image.missing with exit 3, metadata unchecked.
  @slice-75 @ID-IMAGEPIN-04 @local-engine-fixture
  Scenario: Validate the metadata label of an image found by its ID
    Given a doctor checkout
    And the doctor manifest pins the image name "worker" at the fixture image ID
    And a local Engine API fixture that knows the image only by its ID
    And the inspected image devcontainer.metadata label is:
      """
      [{"containerUser":"1000"}]
      """
    When itos-container runs with "doctor --json"
    Then its JSON output reports an inspected image metadata problem at "/0/containerUser" with exit 2
    And no engine mutation or image acquisition was attempted
    And the checkout and host control state are unchanged

  # Replaces ID-DOCTOR-19: a digest RepoDigests does not attest is no longer a
  # defect, so only the platform refusal remains. Fails today at "its JSON problems
  # are exactly ...": doctor lists doctor.image.digest before doctor.image.platform.
  @slice-75 @ID-IMAGEPIN-05 @local-engine-fixture
  Scenario: Refuse only the platform of an image whose RepoDigests lack the requested digest
    Given a doctor checkout
    And a local Engine API fixture with the wrong image digest and platform linux/arm64
    When itos-container runs with "doctor --json"
    Then its JSON problems are exactly "doctor.image.platform" with exit 1
    And its JSON inspection is not ready
    And the problem identifies the requested image reference
