import Link from "next/link";
import { Gauge, GitBranch, ShieldCheck } from "lucide-react";
import { Logo } from "@/components/landing/primitives";

const POINTS = [
   { icon: ShieldCheck, title: "Checked before it goes live", body: "A new server version must respond before it gets traffic." },
   { icon: GitBranch, title: "Deploy on push", body: "Connect a GitHub webhook to ship your default branch." },
   { icon: Gauge, title: "Grows with traffic", body: "Adds app copies when open connections rise." },
];

export default function AuthLayout({
   children,
}: {
   children: React.ReactNode;
}) {
   return (
      <div className="grid min-h-screen bg-ink text-fg lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
         <aside className="dot-grid relative hidden overflow-clip border-r border-hair lg:flex lg:flex-col lg:justify-between lg:p-12">
            <div
               aria-hidden
               className="pointer-events-none absolute left-1/2 top-[-220px] h-[520px] w-[820px] -translate-x-1/2 rounded-[50%] bg-[radial-gradient(closest-side,rgba(139,124,255,0.18),transparent)]"
            />
            <Link href="/" className="relative w-fit">
               <Logo />
            </Link>

            <div className="relative">
               <h1 className="text-[52px] font-semibold leading-[0.98] tracking-[-0.045em]">
                  From Git to live,
                  <br />
                  <span className="text-white/45">the </span>
                  <span className="text-gradient font-serif text-[1.12em] font-normal italic tracking-[-0.02em]">easy</span>
                  <span className="text-white/45"> way.</span>
               </h1>
               <ul className="mt-10 max-w-md space-y-3">
                  {POINTS.map(({ icon: Icon, title, body }) => (
                     <li key={title} className="flex items-start gap-3.5 rounded-xl border border-hair-strong bg-ink/60 p-4 backdrop-blur">
                        <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-signal/30 bg-signal/10 text-signal">
                           <Icon className="h-4 w-4" />
                        </span>
                        <span>
                           <span className="block text-[14px] font-medium text-fg">{title}</span>
                           <span className="mt-0.5 block text-[13px] leading-relaxed text-mute">{body}</span>
                        </span>
                     </li>
                  ))}
               </ul>
            </div>

            <p className="relative font-mono text-[11px] text-faint">Self-hosted deployments · MIT licensed</p>
         </aside>

         <main className="flex flex-col items-center justify-center px-4 py-12 sm:px-6">
            <Link href="/" className="mb-10 lg:hidden">
               <Logo />
            </Link>
            {children}
         </main>
      </div>
   );
}
