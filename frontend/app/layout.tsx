import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "KubePilot | Kubernetes Intelligence",
  description: "Local Kubernetes troubleshooting and AI-assisted diagnostics.",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="en"><body>{children}</body></html>;
}
