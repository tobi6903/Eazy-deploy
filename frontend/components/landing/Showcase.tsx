import { Container, FileCode2, Globe, Hexagon, Sparkles, Terminal } from "lucide-react";
import { Eyebrow, FrameCrosses, Reveal } from "./primitives";

const KINDS = [
  { icon: Hexagon, name: "Node.js", body: "APIs and web servers that start with npm.", needs: "package.json with a start script" },
  { icon: Globe, name: "Static sites", body: "Plain HTML or Vite, served without an app container.", needs: "index.html, or a Vite config that builds to dist" },
  { icon: Sparkles, name: "Python and Streamlit", body: "Web apps, dashboards and small CPU models.", needs: "requirements.txt. Streamlit needs a run command" },
  { icon: FileCode2, name: "Next.js", body: "Full-stack React apps built into a container.", needs: "A Next.js config file and a public folder" },
  { icon: Terminal, name: "Go and Bun", body: "Compiled Go services and Bun apps.", needs: "go.mod with go.sum, or a Bun lock file" },
  { icon: Container, name: "Your Dockerfile", body: "Bring any other stack that runs a web server.", needs: "A Dockerfile in the top folder that exposes your port" },
];

export default function Showcase() {
  return (
    <section id="deploy-types" className="relative scroll-mt-24 border-t border-hair">
      <FrameCrosses />
      <div className="px-5 py-24 sm:px-10 sm:py-32">
        <Reveal>
          <Eyebrow index="03">What you can deploy</Eyebrow>
          <h2 className="max-w-2xl text-balance text-[34px] font-semibold leading-[1.05] tracking-[-0.035em] text-fg sm:text-[48px]">
            Bring your stack. <span className="text-gradient font-serif font-normal italic">We&apos;ll spot it.</span>
          </h2>
          <p className="mt-5 max-w-xl text-[16px] leading-relaxed text-mute">
            Eazy-deploy looks at the files in your top folder to choose how to build your project.
          </p>
        </Reveal>

        <ul className="mt-14 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {KINDS.map(({ icon: Icon, name, body, needs }, i) => (
            <li key={name}>
              <Reveal delay={(i % 3) * 90} className="glow-card h-full rounded-2xl border border-hair-strong bg-panel p-6">
                <span className="flex h-11 w-11 items-center justify-center rounded-xl border border-signal/30 bg-signal/10 text-signal">
                  <Icon className="h-5 w-5" />
                </span>
                <h3 className="mt-5 text-[17px] font-medium tracking-tight text-fg">{name}</h3>
                <p className="mt-2 text-[14px] leading-relaxed text-mute">{body}</p>
                <p className="mt-4 border-t border-hair pt-4 font-mono text-[11.5px] leading-relaxed text-mute">
                  <span className="text-signal">Needs:</span> {needs}
                </p>
              </Reveal>
            </li>
          ))}
        </ul>

        <p className="mt-6 text-[13px] text-mute">
          By default each app copy gets 512 MB of memory and half a CPU, and an image build must finish within 10 minutes.
        </p>
      </div>
    </section>
  );
}
