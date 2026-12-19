# Slice-117 pi smoke check

Status: Not yet run.

This records the person's real-model check of headless pi on their own login. Never paste a login,
or any command output that holds one, into this file, an issue or a commit.

## CI tiers

The local rows prove the generated configuration and the approval with a stand-in CLI. The engine
rows (ID-PI-05 to ID-PI-07) run the real CLI and engine offline, with a synthetic login and a fake
model. None of them uses a real account or an outside model.

## Steps

In a checkout with the policy and a Node 22.19 or later image from
[Headless pi](../CLI.md#headless-pi):

```sh
itos container approve
itos container run -- pi -p --model <provider/model> "Reply with the word ready."
```

## Record

- Date:
- Host and engine:
- Image:
- Provider and model:
- Result on stdout:
- The host's pi still signed in afterwards:
