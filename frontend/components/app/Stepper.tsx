import { Fragment } from "react";
import { Check } from "lucide-react";

const STEPS = ["Repository", "Configure", "Deploy"];

/** Shows where you are in the three-step flow of putting a project live. */
export function Stepper({ current }: { current: number }) {
   return (
      <ol aria-label="Progress" className="flex items-center justify-center gap-2 text-[12px] sm:gap-3">
         {STEPS.map((label, i) => {
            const done = i < current;
            const active = i === current;
            return (
               <Fragment key={label}>
                  {i > 0 && <li aria-hidden className={`h-px w-6 sm:w-12 ${i <= current ? "bg-signal/70" : "bg-hair-strong"}`} />}
                  <li aria-current={active ? "step" : undefined} className="flex items-center gap-2">
                     <span
                        className={`flex h-6 w-6 items-center justify-center rounded-full border font-mono text-[11px] ${
                           done
                              ? "border-signal bg-signal text-black"
                              : active
                                ? "border-signal bg-signal/15 text-fg shadow-[0_0_14px_-2px_var(--color-signal)]"
                                : "border-hair-strong text-mute"
                        }`}
                     >
                        {done ? <Check className="h-3.5 w-3.5" /> : i + 1}
                     </span>
                     <span className={active ? "font-medium text-fg" : "text-mute"}>{label}</span>
                  </li>
               </Fragment>
            );
         })}
      </ol>
   );
}
