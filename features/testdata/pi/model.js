// A fake model on loopback for slice-117's engine row: it points a synthetic pi provider at itself in
// pi's agent folder, runs `pi -p <prompt>`, and keeps the request it was sent in model-seen.json.
// Standard output is pi's alone.
const fs = require("fs");
const http = require("http");
const path = require("path");
const { spawn } = require("child_process");

const [prompt, reply] = process.argv.slice(2);

const server = http.createServer((request, response) => {
  let body = "";
  request.on("data", (chunk) => (body += chunk));
  request.on("end", () => {
    fs.writeFileSync("model-seen.json", JSON.stringify({ authorization: request.headers.authorization, body }));
    const chunk = (delta, finish) =>
      `data: ${JSON.stringify({ id: "synthetic", object: "chat.completion.chunk", created: 0, model: "fake-model", choices: [{ index: 0, delta, finish_reason: finish }] })}\n\n`;
    response.writeHead(200, { "content-type": "text/event-stream" });
    response.end(chunk({ role: "assistant", content: reply }, null) + chunk({}, "stop") + "data: [DONE]\n\n");
  });
});

server.listen(0, "127.0.0.1", () => {
  const baseUrl = `http://127.0.0.1:${server.address().port}/v1`;
  const models = { providers: { fake: { baseUrl, api: "openai-completions", models: [{ id: "fake-model" }] } } };
  fs.writeFileSync(path.join(process.env.PI_CODING_AGENT_DIR, "models.json"), JSON.stringify(models));
  const pi = spawn("pi", ["-p", "--model", "fake/fake-model", prompt], { stdio: ["ignore", "inherit", "inherit"] });
  pi.on("error", (error) => {
    console.error(error.message);
    process.exit(127);
  });
  pi.on("exit", (code) => process.exit(code ?? 1));
});
