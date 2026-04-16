import type { NextConfig } from "next";

const isStaticExport = process.env.STATIC_EXPORT === "1";

const nextConfig: NextConfig = {
  output: isStaticExport ? "export" : "standalone",
  images: { unoptimized: true },
  ...(!isStaticExport
    ? {
        async rewrites() {
          const backendUrl = process.env.BACKEND_URL || "http://localhost:8082";
          return [
            { source: "/api/game/:path*", destination: `${backendUrl}/api/game/:path*` },
            { source: "/api/visit", destination: `${backendUrl}/api/visit` },
          ];
        },
      }
    : {}),
};

export default nextConfig;
