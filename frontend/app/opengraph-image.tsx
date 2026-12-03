import { renderSocialCard } from "@/components/og/SocialCard";

export const alt = "Eazy-deploy — From Git to live, the easy way.";
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

export default function OpenGraphImage() {
  return renderSocialCard();
}
