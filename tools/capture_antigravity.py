"""
mitmproxy addon: capture Antigravity ↔ Google API traffic.
Extracts all P0/P1 blind-spot data for 2API implementation.

Usage (called by run_capture.sh, or standalone):
    mitmdump --mode upstream:http://127.0.0.1:7897 -p 8080 \
             --ssl-insecure -s capture_antigravity.py
"""

import json
import os
import sys
from datetime import datetime
from mitmproxy import http, ctx

TARGET_HOSTS = (
    "cloudcode-pa.googleapis.com",
    "daily-cloudcode-pa.googleapis.com",
    "daily-cloudcode-pa.sandbox.googleapis.com",
    "antigravity-unleash.goog",
)

ENDPOINT_MAP = {
    "loadCodeAssist":           "LoadCodeAssist",
    "onboardUser":              "OnboardUser",
    "generateContent":          "GenerateContent",
    "streamGenerateContent":    "StreamGenerateContent",
    "recordCodeAssistMetrics":  "RecordCodeAssistMetrics",
    "fetchAvailableModels":     "FetchAvailableModels",
    "streamGenerateChat":       "StreamGenerateChat",
    "generateChat":             "GenerateChat",
    "countTokens":              "CountTokens",
    "fetchAdminControls":       "FetchAdminControls",
    "getUserStatus":            "GetUserStatus",
    "recordClientEvent":        "RecordClientEvent",
    "recordCascadeUsage":       "RecordCascadeUsage",
    "recordOpportunities":      "RecordOpportunities",
    "getUnleashContextFields":  "GetUnleashContextFields",
}


class AntigravityCapture:
    def __init__(self):
        self.flows = []
        self.count = 0
        self.start = datetime.now()
        self.session_id = self.start.strftime("%Y%m%d_%H%M%S")

        self.findings = {
            "x_goog_api_client": set(),
            "user_agents": set(),
            "model_values": {},
            "completion_modes": set(),
            "completion_methods": set(),
            "chat_fields": set(),
            "request_types": set(),
            "endpoints": set(),
            "headers_by_endpoint": {},
            "sse_samples": [],
            "load_code_assist_response": None,
        }

        self.out_dir = os.path.join(
            os.path.dirname(os.path.abspath(__file__)), "captures"
        )
        os.makedirs(self.out_dir, exist_ok=True)

    # ── hooks ────────────────────────────────────────────────────────────

    def request(self, flow: http.HTTPFlow):
        if self._target(flow):
            ctx.log.alert(f">>> {flow.request.method} {flow.request.pretty_url}")

    def response(self, flow: http.HTTPFlow):
        if not self._target(flow):
            return
        self.count += 1
        ep = self._endpoint(flow.request.pretty_url)
        rec = self._record(flow, ep)
        self.flows.append(rec)
        self._extract(rec)
        self._pretty(rec)

    def done(self):
        self._save()
        self._summary()

    # ── targeting ────────────────────────────────────────────────────────

    @staticmethod
    def _target(flow: http.HTTPFlow) -> bool:
        return any(h in flow.request.host for h in TARGET_HOSTS)

    @staticmethod
    def _endpoint(url: str) -> str:
        for key in ENDPOINT_MAP:
            if key in url:
                return key
        return "other"

    # ── record builder ───────────────────────────────────────────────────

    def _record(self, flow: http.HTTPFlow, ep: str) -> dict:
        return {
            "n": self.count,
            "ts": datetime.now().isoformat(),
            "endpoint": ep,
            "label": ENDPOINT_MAP.get(ep, ep),
            "url": flow.request.pretty_url,
            "method": flow.request.method,
            "req_headers": dict(flow.request.headers),
            "req_body": self._body(flow.request.content),
            "resp_status": flow.response.status_code,
            "resp_headers": dict(flow.response.headers),
            "resp_body": self._body(flow.response.content, limit=200000),
            "resp_ct": flow.response.headers.get("content-type", ""),
        }

    @staticmethod
    def _body(raw: bytes | None, limit: int = 0) -> object:
        if not raw:
            return None
        try:
            text = raw.decode("utf-8", errors="replace")
            if limit and len(text) > limit:
                text = text[:limit] + f"\n[…truncated, {len(raw)} bytes total]"
            try:
                return json.loads(text)
            except json.JSONDecodeError:
                return text
        except Exception:
            return f"[binary {len(raw)}B]"

    # ── finding extraction ───────────────────────────────────────────────

    def _extract(self, r: dict):
        h = r["req_headers"]
        ep = r["endpoint"]

        val = h.get("x-goog-api-client", "")
        if val:
            self.findings["x_goog_api_client"].add(val)

        ua = h.get("user-agent", "")
        if ua and any(kw in ua.lower() for kw in ("antigravity", "codeium", "gccl")):
            self.findings["user_agents"].add(ua)

        self.findings["endpoints"].add(ep)
        self.findings["headers_by_endpoint"][ep] = dict(h)

        body = r["req_body"]
        if isinstance(body, dict):
            self._model(body, ep)
            self._rtype(body)
            if ep == "recordCodeAssistMetrics":
                self._metrics(body)
            if "chat" in ep.lower() or "Chat" in ep:
                self.findings["chat_fields"].update(body.keys())

        if ep == "loadCodeAssist" and r["resp_body"]:
            self.findings["load_code_assist_response"] = r["resp_body"]

        resp_body = r["resp_body"]
        if ep == "fetchAvailableModels" and resp_body:
            self.findings["fetch_available_models_response"] = resp_body

        if "event-stream" in r["resp_ct"] and r["resp_body"]:
            sample = r["resp_body"]
            if isinstance(sample, str):
                lines = sample.split("\n")[:10]
                self.findings["sse_samples"].append("\n".join(lines))

    def _model(self, body: dict, ep: str):
        for key in ("model", "modelId", "model_id"):
            if key in body:
                self.findings["model_values"][f"{ep}.{key}"] = body[key]
        inner = body.get("request")
        if isinstance(inner, dict):
            for key in ("model", "modelId"):
                if key in inner:
                    self.findings["model_values"][f"{ep}.request.{key}"] = inner[key]

    def _rtype(self, body: dict):
        for key in ("requestType", "request_type"):
            if key in body:
                self.findings["request_types"].add(str(body[key]))

    def _metrics(self, body: dict):
        self._dig(body, "completionMode", self.findings["completion_modes"])
        self._dig(body, "completionMethod", self.findings["completion_methods"])
        self._dig(body, "completion_mode", self.findings["completion_modes"])
        self._dig(body, "completion_method", self.findings["completion_methods"])

    def _dig(self, obj, field: str, out: set):
        if isinstance(obj, dict):
            if field in obj:
                out.add(str(obj[field]))
            for v in obj.values():
                self._dig(v, field, out)
        elif isinstance(obj, list):
            for item in obj:
                self._dig(item, field, out)

    # ── pretty-print ─────────────────────────────────────────────────────

    def _pretty(self, r: dict):
        sep = "=" * 72
        ctx.log.alert(f"\n{sep}")
        ctx.log.alert(f" #{r['n']}  {r['label']}  [{r['resp_status']}]")
        ctx.log.alert(f" {r['method']} {r['url']}")
        h = r["req_headers"]

        for tag, key in [
            ("X-Goog-Api-Client", "x-goog-api-client"),
            ("User-Agent",        "user-agent"),
            ("Content-Type",      "content-type"),
            ("X-Goog-User-Project", "x-goog-user-project"),
            ("TraceID",           "x-cloudaicompanion-trace-id"),
        ]:
            v = h.get(key, "")
            if v:
                ctx.log.alert(f" * {tag}: {v}")

        body = r["req_body"]
        if isinstance(body, dict):
            for f in ("model", "modelId", "requestType", "userAgent",
                      "completionMode", "completionMethod"):
                if f in body:
                    ctx.log.alert(f" * body.{f}: {body[f]}")
            inner = body.get("request")
            if isinstance(inner, dict) and "model" in inner:
                ctx.log.alert(f" * body.request.model: {inner['model']}")

        ctx.log.alert(f" --- request body ---")
        self._log_json(body, max_lines=40)
        ctx.log.alert(f" --- response body (preview) ---")
        self._log_json(r["resp_body"], max_lines=20)
        ctx.log.alert(sep)

    def _log_json(self, obj, max_lines=30):
        if obj is None:
            ctx.log.alert("  (empty)")
            return
        if isinstance(obj, dict):
            text = json.dumps(obj, indent=2, ensure_ascii=False)
        else:
            text = str(obj)
        lines = text.split("\n")
        for line in lines[:max_lines]:
            ctx.log.alert(f"  {line}")
        if len(lines) > max_lines:
            ctx.log.alert(f"  ... ({len(lines)} lines total)")

    # ── save & summary ───────────────────────────────────────────────────

    def _save(self):
        if not self.flows:
            ctx.log.alert("No flows captured.")
            return

        def ser(v):
            if isinstance(v, set):
                return sorted(v)
            return v

        payload = {
            "session": {
                "start": self.start.isoformat(),
                "end": datetime.now().isoformat(),
                "count": self.count,
            },
            "findings": {k: ser(v) for k, v in self.findings.items()},
            "flows": self.flows,
        }
        path = os.path.join(self.out_dir, f"capture_{self.session_id}.json")
        with open(path, "w", encoding="utf-8") as f:
            json.dump(payload, f, indent=2, ensure_ascii=False, default=str)
        ctx.log.alert(f"\nSaved → {path}")

    def _summary(self):
        F = self.findings
        bar = "=" * 72
        ctx.log.alert(f"\n{bar}")
        ctx.log.alert("  CAPTURE SUMMARY")
        ctx.log.alert(bar)
        ctx.log.alert(f"  Duration : {datetime.now() - self.start}")
        ctx.log.alert(f"  Flows    : {self.count}")
        ctx.log.alert(f"  Endpoints: {', '.join(sorted(F['endpoints']))}")

        ctx.log.alert(f"\n  ── P1: X-Goog-Api-Client (gccl version) ──")
        for v in sorted(F["x_goog_api_client"]) or ["NOT CAPTURED"]:
            ctx.log.alert(f"  {v}")

        ctx.log.alert(f"\n  ── P0: model field values ──")
        if F["model_values"]:
            for k, v in F["model_values"].items():
                ctx.log.alert(f"  {k} = {v}")
        else:
            ctx.log.alert("  NOT CAPTURED")

        ctx.log.alert(f"\n  ── P1: CompletionMode / CompletionMethod ──")
        ctx.log.alert(f"  modes   : {sorted(F['completion_modes']) or 'NOT CAPTURED'}")
        ctx.log.alert(f"  methods : {sorted(F['completion_methods']) or 'NOT CAPTURED'}")

        ctx.log.alert(f"\n  ── P1: Chat request fields ──")
        if F["chat_fields"]:
            for v in sorted(F["chat_fields"]):
                ctx.log.alert(f"  {v}")
        else:
            ctx.log.alert("  NOT CAPTURED")

        ctx.log.alert(f"\n  ── Info: User-Agent ──")
        for v in sorted(F["user_agents"]) or ["NOT CAPTURED"]:
            ctx.log.alert(f"  {v}")

        ctx.log.alert(f"\n  ── Info: RequestType values ──")
        ctx.log.alert(f"  {sorted(F['request_types']) or 'NOT CAPTURED'}")

        if F["load_code_assist_response"]:
            ctx.log.alert(f"\n  ── LoadCodeAssist response (top-level keys) ──")
            resp = F["load_code_assist_response"]
            if isinstance(resp, dict):
                for k in sorted(resp.keys()):
                    v = resp[k]
                    preview = json.dumps(v, ensure_ascii=False)
                    if len(preview) > 120:
                        preview = preview[:120] + "..."
                    ctx.log.alert(f"  {k}: {preview}")

        if F["sse_samples"]:
            ctx.log.alert(f"\n  ── SSE format sample ──")
            ctx.log.alert(f"  {F['sse_samples'][0][:500]}")

        ctx.log.alert(bar)


addons = [AntigravityCapture()]
