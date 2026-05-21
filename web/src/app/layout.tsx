import type { Metadata } from "next";
import { Cinzel, Space_Mono } from "next/font/google";
import { Navbar } from "@/components/layout/navbar";
import "./globals.css";

const cinzel = Cinzel({
  subsets: ["latin"],
  variable: "--font-cinzel",
  display: "swap",
});

const spaceMono = Space_Mono({
  subsets: ["latin"],
  weight: ["400", "700"],
  variable: "--font-space-mono",
  display: "swap",
});

export const metadata: Metadata = {
  title: { default: "Azath | Trap Your Secrets", template: "%s | Azath" },
  description:
    "The AI-powered secret scanner that protects your codebase before secrets escape.",
  keywords: [
    "secret scanner",
    "security",
    "git",
    "API keys",
    "credentials",
    "devsecops",
  ],
  authors: [{ name: "Azath" }],
  creator: "Azath",
  metadataBase: new URL("https://azath.sh"),
  openGraph: {
    type: "website",
    locale: "en_US",
    url: "https://azath.sh",
    siteName: "Azath",
    title: "Azath | Trap Your Secrets",
    description:
      "The AI-powered secret scanner that protects your codebase before secrets escape.",
  },
  twitter: {
    card: "summary_large_image",
    title: "Azath | Trap Your Secrets",
    description:
      "The AI-powered secret scanner that protects your codebase before secrets escape.",
    creator: "@azathsh",
  },
  robots: {
    index: true,
    follow: true,
    googleBot: {
      index: true,
      follow: true,
      "max-video-preview": -1,
      "max-image-preview": "large",
      "max-snippet": -1,
    },
  },
  icons: {
    icon: "/favicon.ico",
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body
        className={`${cinzel.variable} ${spaceMono.variable} antialiased bg-background text-foreground`}
      >
        <Navbar />
        {children}
      </body>
    </html>
  );
}
