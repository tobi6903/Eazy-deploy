// Values that differ between installations. Next.js fixes NEXT_PUBLIC_* at build time.
export const SITE_URL = process.env.NEXT_PUBLIC_SITE_URL || "http://localhost:3000";

// Deployed apps are served at <name>.<BASE_DOMAIN>.
export const BASE_DOMAIN = process.env.NEXT_PUBLIC_BASE_DOMAIN || "localhost:8000";
const BASE_PROTOCOL = process.env.NEXT_PUBLIC_BASE_DOMAIN_PROTOCOL || "http";

export const appUrl = (name: string) => `${BASE_PROTOCOL}://${name}.${BASE_DOMAIN}`;

// DNS targets shown to users who add a custom domain.
export const CNAME_TARGET = BASE_DOMAIN.split(":")[0];
export const SERVER_IP = process.env.NEXT_PUBLIC_SERVER_IP || "your-server-ip";

// Set NEXT_PUBLIC_GITHUB_URL to an empty value to hide source links.
export const GITHUB_URL = process.env.NEXT_PUBLIC_GITHUB_URL ?? "https://github.com/tobi6903/Eazy-deploy";
