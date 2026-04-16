import type { NextConfig } from "next";

const backendUrl = process.env.BACKEND_URL || "http://localhost:8082";

const nextConfig: NextConfig = {
  output: "standalone",
  async rewrites() {
    return [
      {
        source: "/api/game/:path*",
        destination: `${backendUrl}/api/game/:path*`,
      },
      {
        source: "/api/visit",
        destination: `${backendUrl}/api/visit`,
      },
    ];
  },
};

export default nextConfig;
