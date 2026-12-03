import { Plus } from "lucide-react";
import { Eyebrow, FrameCrosses, Reveal } from "./primitives";

const QUESTIONS = [
  { q: "Do I need Kubernetes?", a: "No. Eazy-deploy runs on a single machine with Docker." },
  {
    q: "What happens if a new release fails?",
    a: "For server apps, a version that never responds is removed, and the version already live keeps serving.",
  },
  {
    q: "Can I roll back?",
    a: "Server apps can return to a recent release while its image is still kept. Images for the three newest successful releases are kept. Static sites can't be rolled back yet.",
  },
  {
    q: "Can I deploy a machine learning app?",
    a: "Small models that run on a CPU are the best fit. There is no GPU setup, and each app copy has 512 MB of memory. For PyTorch, use the CPU-only package so the build stays small.",
  },
  {
    q: "Is it ready for public use?",
    a: "Test your own setup, including HTTPS and domains, on a staging server first. People who deploy run their code on your server, so share invite codes only with people you trust.",
  },
];

export default function Faq() {
  return (
    <section id="faq" className="relative scroll-mt-24 border-t border-hair">
      <FrameCrosses />
      <div className="grid gap-12 px-5 py-24 sm:px-10 sm:py-32 lg:grid-cols-[minmax(0,4fr)_minmax(0,6fr)]">
        <Reveal>
          <Eyebrow index="05">Questions</Eyebrow>
          <h2 className="text-balance text-[34px] font-semibold leading-[1.05] tracking-[-0.035em] text-fg sm:text-[48px]">
            Good to know <span className="text-gradient font-serif font-normal italic">before you start.</span>
          </h2>
        </Reveal>
        <Reveal delay={100} className="space-y-3">
          {QUESTIONS.map(({ q, a }) => (
            <details key={q} className="group rounded-xl border border-hair-strong bg-panel px-5 open:border-signal/40">
              <summary className="flex cursor-pointer list-none items-center justify-between gap-4 py-4 text-[15px] font-medium text-fg [&::-webkit-details-marker]:hidden">
                {q}
                <Plus className="h-4 w-4 shrink-0 text-signal transition-transform group-open:rotate-45" />
              </summary>
              <p className="pb-5 text-[14px] leading-relaxed text-mute">{a}</p>
            </details>
          ))}
        </Reveal>
      </div>
    </section>
  );
}
