// API base URL. In production (static export), this points to the Go backend directly.
// In dev, it's empty so requests go through Next.js rewrites.
export const API_URL = process.env.NEXT_PUBLIC_API_URL || "";
