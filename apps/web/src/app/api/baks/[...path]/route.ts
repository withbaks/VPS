import { NextRequest, NextResponse } from "next/server";

const API_BASE =
  process.env.BAKS_API_URL?.replace(/\/$/, "") ||
  process.env.NEXT_PUBLIC_BAKS_API_URL?.replace(/\/$/, "") ||
  "http://127.0.0.1:43122";

async function proxy(req: NextRequest, path: string[]) {
  const target = `${API_BASE}/${path.join("/")}${req.nextUrl.search}`;
  const headers: Record<string, string> = {
    Accept: req.headers.get("Accept") || "*/*",
  };
  const auth = req.headers.get("Authorization");
  if (auth) headers.Authorization = auth;
  const team = req.headers.get("X-Baks-Team");
  if (team) headers["X-Baks-Team"] = team;
  const init: RequestInit = {
    method: req.method,
    headers,
    cache: "no-store",
  };

  if (req.method !== "GET" && req.method !== "HEAD") {
    const ct = req.headers.get("Content-Type");
    if (ct) {
      headers["Content-Type"] = ct;
    }
    // Preserve binary multipart / octet-stream bodies. Do not force JSON.
    const buf = await req.arrayBuffer();
    if (buf.byteLength > 0) {
      init.body = buf;
      if (!ct) {
        headers["Content-Type"] = "application/json";
      }
    } else if (!ct) {
      headers["Content-Type"] = "application/json";
    }
  }

  try {
    const upstream = await fetch(target, init);
    const contentType =
      upstream.headers.get("Content-Type") || "application/json";

    // Stream plain log tails through without buffering as JSON.
    if (contentType.includes("text/plain")) {
      return new NextResponse(upstream.body, {
        status: upstream.status,
        headers: {
          "Content-Type": contentType,
          "Cache-Control": "no-cache",
        },
      });
    }

    const body = await upstream.text();
    return new NextResponse(body, {
      status: upstream.status,
      headers: {
        "Content-Type": contentType,
      },
    });
  } catch (error) {
    return NextResponse.json(
      {
        error: "upstream_unreachable",
        message:
          error instanceof Error ? error.message : "Could not reach control plane",
        target,
      },
      { status: 502 },
    );
  }
}

type RouteContext = { params: Promise<{ path: string[] }> };

export async function GET(req: NextRequest, ctx: RouteContext) {
  const { path } = await ctx.params;
  return proxy(req, path);
}

export async function POST(req: NextRequest, ctx: RouteContext) {
  const { path } = await ctx.params;
  return proxy(req, path);
}

export async function DELETE(req: NextRequest, ctx: RouteContext) {
  const { path } = await ctx.params;
  return proxy(req, path);
}

export async function PUT(req: NextRequest, ctx: RouteContext) {
  const { path } = await ctx.params;
  return proxy(req, path);
}

export async function PATCH(req: NextRequest, ctx: RouteContext) {
  const { path } = await ctx.params;
  return proxy(req, path);
}
