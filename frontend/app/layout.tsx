import type { Metadata } from "next";
import { Geist, Geist_Mono, Instrument_Serif } from "next/font/google";
import "./globals.css";
import { SITE_URL } from "@/lib/site";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

const instrumentSerif = Instrument_Serif({
  variable: "--font-instrument-serif",
  subsets: ["latin"],
  weight: "400",
  style: ["normal", "italic"],
});

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title: {
    default: "Eazy-deploy | From Git to live, the easy way",
    template: "%s | Eazy-deploy",
  },
  description: "Eazy-deploy is a self-hosted deployment platform. It builds your Git repository, health-checks each new version and routes traffic to your app.",
  openGraph: {
    title: "Eazy-deploy | From Git to live, the easy way",
    description: "A self-hosted deployment platform with health-checked rollouts and automatic scaling.",
    url: SITE_URL,
    siteName: "Eazy-deploy",
    locale: "en_US",
    type: "website",
  },
  twitter: {
    card: "summary_large_image",
    title: "Eazy-deploy | From Git to live, the easy way",
    description: "A self-hosted deployment platform with health-checked rollouts and automatic scaling.",
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      className={`${geistSans.variable} ${geistMono.variable} ${instrumentSerif.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">{children}</body>
    </html>
  );
}
