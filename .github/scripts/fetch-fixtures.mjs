// Same-origin HTTP fixtures for the Go WASM fetch package integration tests.
// These endpoints are only served by the test runner, never by Linear apps.
export async function serveFetchFixture(req, res) {
  const url = new URL(req.url, "http://localhost");
  if (!url.pathname.startsWith("/__fetch_test__/")) return false;
  const route = url.pathname.slice("/__fetch_test__/".length);
  const json = (data, status = 200) => {
    res.writeHead(status, { "Content-Type": "application/json", "X-Test-Header": "linear" });
    res.end(JSON.stringify(data));
  };
  switch (route) {
    case "json": {
      if (req.method === "GET") json({ name: "Tom" });
      else {
        const chunks = [];
        for await (const chunk of req) chunks.push(chunk);
        json(JSON.parse(Buffer.concat(chunks).toString("utf8")));
      }
      break;
    }
    case "echo": {
      const chunks = [];
      for await (const chunk of req) chunks.push(chunk);
      const body = Buffer.concat(chunks);
      const contentType = req.headers["content-type"] || "";
      const form = [];
      if (contentType.startsWith("multipart/form-data")) {
        const entries = await new Response(body, { headers: { "Content-Type": contentType } }).formData();
        for (const [key, value] of entries) {
          if (typeof value === "string") form.push({ key, value });
          else form.push({ key, file: value.name, type: value.type, value: await value.text() });
        }
      }
      json({ method: req.method, query: [...url.searchParams], authorization: req.headers.authorization || "",
        contentType, body: body.toString("base64"), form });
      break;
    }
    case "error": json({ error: "not found" }, 404); break;
    case "empty": res.writeHead(204).end(); break;
    case "redirect": res.writeHead(302, { Location: "/__fetch_test__/json" }).end(); break;
    case "disconnect": req.socket.destroy(); break;
    case "slow":
    case "slow-body": {
      if (route === "slow-body") {
        res.writeHead(200, { "Content-Type": "text/plain" });
        res.write("partial");
      }
      const timer = setTimeout(() => res.end("done"), 3000);
      res.on("close", () => clearTimeout(timer));
      break;
    }
    default: res.writeHead(404).end();
  }
  return true;
}
