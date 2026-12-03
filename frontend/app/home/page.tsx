"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Activity, ArrowUpRight, Box, Clock, Command, GitBranch, Layers, Plus, Search, TriangleAlert } from "lucide-react";
import { AppHeader } from "@/components/app/AppHeader";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE;

type Project = Record<string, string | undefined>;

const pick = (p: Project, a: string, b: string) => p[a] || p[b] || "";

function statusMeta(rawStatus: string) {
   const status = (rawStatus || "").toLowerCase();
   switch (status) {
      case "deployed":
      case "success":
      case "running":
         return { label: "Live", dot: "bg-ok shadow-[0_0_8px_var(--color-ok)]", text: "text-ok" };
      case "failed":
         return { label: "Failed", dot: "bg-red-500 shadow-[0_0_8px_rgba(239,68,68,0.6)]", text: "text-red-400" };
      case "cloning":
      case "building":
      case "pending":
         return {
            label: status[0].toUpperCase() + status.slice(1),
            dot: "bg-signal animate-pulse shadow-[0_0_8px_var(--color-signal)]",
            text: "text-signal",
         };
      default:
         return { label: status || "Unknown", dot: "bg-faint", text: "text-mute" };
   }
}

const FILTERS = ["All", "Live", "Failed"] as const;
const FILTER_STYLE = {
   All: { icon: Layers, caption: "All projects", tint: "text-signal" },
   Live: { icon: Activity, caption: "Live now", tint: "text-ok" },
   Failed: { icon: TriangleAlert, caption: "Need attention", tint: "text-red-400" },
};

// Friendly names and avatar colours for the project types the API reports.
const FRAMEWORKS: Record<string, [string, string]> = {
   nextjs: ["Next.js", "from-slate-200 to-slate-400"],
   "nextjs-bun": ["Next.js with Bun", "from-slate-200 to-slate-400"],
   vite: ["Vite", "from-amber-300 to-fuchsia-400"],
   "vite-bun": ["Vite with Bun", "from-amber-300 to-fuchsia-400"],
   "static-html": ["Static HTML", "from-orange-300 to-rose-400"],
   nodejs: ["Node.js", "from-emerald-300 to-green-400"],
   python: ["Python", "from-sky-300 to-yellow-300"],
   go: ["Go", "from-cyan-300 to-sky-400"],
   bun: ["Bun", "from-amber-100 to-orange-300"],
   docker: ["Docker", "from-blue-300 to-indigo-400"],
};
type Filter = (typeof FILTERS)[number];

const formatRepo =  (url: string) =>
   url ? url.replace(/^https?:\/\/(www\.)?github\.com\//, "").replace(/\.git$/, "") : "Unknown repository";

function formatDate(dateString: string) {
   const date = new Date(dateString);
   if (!dateString || isNaN(date.getTime())) return "Unknown";
   return date.toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });
}

function ProjectCard({ project }: { project: Project }) {
   const id = pick(project, "ID", "id");
   const name = pick(project, "Name", "name");
   const repoUrl = pick(project, "RepositoryURL", "repository_url");
   const rawFramework = pick(project, "Framework", "framework") || "docker";
   const [framework, avatar] = FRAMEWORKS[rawFramework] ?? [rawFramework, "from-violet-300 to-indigo-400"];
   const status = statusMeta(pick(project, "Status", "status") || "pending");
   const createdAt = pick(project, "CreatedAt", "created_at");
   const rawUrl = pick(project, "ProductionURL", "production_url");
   const productionUrl = rawUrl ? (rawUrl.startsWith("http") ? rawUrl : `https://${rawUrl}`) : "";

   return (
      <div className="glow-card group relative flex flex-col rounded-2xl border border-hair-strong bg-panel p-5">
         <Link href={`/project/${id}`} className="absolute inset-0 rounded-xl" aria-label={`Open ${name}`} />

         <div className="flex items-start justify-between gap-3">
            <div className="flex min-w-0 items-center gap-3">
               <span className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br font-mono text-sm font-bold uppercase text-black ${avatar}`}>
                  {name.slice(0, 1)}
               </span>
               <div className="min-w-0">
                  <h3 className="truncate text-[15px] font-medium tracking-tight text-fg">{name}</h3>
                  <p className="truncate font-mono text-[11px] text-faint">{framework}</p>
               </div>
            </div>
            <span className={`flex shrink-0 items-center gap-1.5 rounded-full border border-hair-strong bg-ink px-2.5 py-1 text-[11px] font-medium ${status.text}`}>
               <span className={`h-1.5 w-1.5 rounded-full ${status.dot}`} />
               {status.label}
            </span>
         </div>

         <div className="mt-5 flex items-center gap-2 text-[13px] text-mute">
            <GitBranch className="h-3.5 w-3.5 shrink-0 text-faint" />
            <span className="truncate font-mono text-[12px]">{formatRepo(repoUrl)}</span>
         </div>

         <div className="mt-5 flex items-center justify-between gap-3 border-t border-hair pt-4 text-[12px]">
            {productionUrl ? (
               <a
                  href={productionUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="relative z-10 flex min-w-0 items-center gap-1 font-mono text-[11.5px] text-mute transition-colors hover:text-signal"
               >
                  <span className="truncate">{productionUrl.replace(/^https?:\/\//, "")}</span>
                  <ArrowUpRight className="h-3 w-3 shrink-0" />
               </a>
            ) : (
               <span className="font-mono text-[11.5px] text-faint">Not deployed yet</span>
            )}
            <span className="flex shrink-0 items-center gap-1 text-faint">
               <Clock className="h-3 w-3" />
               {formatDate(createdAt)}
            </span>
         </div>
      </div>
   );
}

function EmptyState({ icon: Icon, title, body, action }: { icon: typeof Box; title: string; body: string; action: React.ReactNode }) {
   return (
      <div className="dot-grid flex flex-col items-center justify-center rounded-2xl border border-dashed border-hair-strong px-6 py-20 text-center">
         <span className="mb-4 flex h-11 w-11 items-center justify-center rounded-xl border border-hair-strong bg-panel">
            <Icon className="h-5 w-5 text-mute" />
         </span>
         <h3 className="text-[15px] font-medium text-fg">{title}</h3>
         <p className="mt-1 max-w-sm text-[13px] text-mute">{body}</p>
         <div className="mt-6">{action}</div>
      </div>
   );
}

export default function HomePage() {
   const [searchQuery, setSearchQuery] = useState("");
   const [filter, setFilter] = useState<Filter>("All");
   const [projects, setProjects] = useState<Project[]>([]);
   const [isLoading, setIsLoading] = useState(true);

   useEffect(() => {
      const load = async () => {
         try {
            const res = await fetch(`${API_BASE}/projects`, { credentials: "include" });
            if (res.status === 401) {
               window.location.href = "/auth/login";
               return;
            }
            if (res.ok) setProjects((await res.json()) || []);
         } catch (err) {
            console.error("Error fetching projects:", err);
         } finally {
            setIsLoading(false);
         }
      };
      load();
   }, []);

   useEffect(() => {
      const onKey = (e: KeyboardEvent) => {
         if ((e.metaKey || e.ctrlKey) && e.key === "k") {
            e.preventDefault();
            document.getElementById("project-search")?.focus();
         }
      };
      window.addEventListener("keydown", onKey);
      return () => window.removeEventListener("keydown", onKey);
   }, []);

   const query = searchQuery.toLowerCase();
   const matchesFilter = (p: Project, f: Filter) => f === "All" || statusMeta(pick(p, "Status", "status") || "pending").label === f;
   const filtered = projects.filter(
      (p) =>
         matchesFilter(p, filter) &&
         (pick(p, "Name", "name").toLowerCase().includes(query) ||
            pick(p, "RepositoryURL", "repository_url").toLowerCase().includes(query)),
   );

   const createButton = (
      <Link href="/project/create" className="ui-btn-accent px-3.5 py-2 text-[13px]">
         <Plus className="h-4 w-4" />
         New project
      </Link>
   );

   return (
      <div className="app-ambient min-h-screen bg-ink text-fg">
         <AppHeader crumbs={[{ label: "Projects" }]} />

         <main className="mx-auto max-w-6xl px-4 py-10 sm:px-6 sm:py-14">
            <div className="flex flex-col gap-6 sm:flex-row sm:items-end sm:justify-between">
               <div>
                  <h1 className="text-[32px] font-semibold tracking-[-0.035em]">
                     Your <span className="text-gradient">projects</span>
                  </h1>
                  <p className="mt-1 text-sm text-mute">
                     {isLoading
                        ? "Loading your projects…"
                        : "Everything you've added, in one place."}
                  </p>
               </div>
               <div className="flex items-center gap-2">
                  <div className="group relative w-full sm:w-72">
                     <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-faint transition-colors group-focus-within:text-fg" />
                     <input
                        id="project-search"
                        type="text"
                        placeholder="Search projects"
                        value={searchQuery}
                        onChange={(e) => setSearchQuery(e.target.value)}
                        className="ui-input py-2 pl-9 pr-12 text-[13px]"
                     />
                     <kbd className="pointer-events-none absolute right-2.5 top-1/2 flex -translate-y-1/2 items-center gap-0.5 rounded border border-hair-strong px-1.5 py-0.5 font-mono text-[10px] text-faint">
                        <Command className="h-2.5 w-2.5" />K
                     </kbd>
                  </div>
                  <div className="shrink-0">{createButton}</div>
               </div>
            </div>

            {!isLoading && projects.length > 0 && (
               <div role="group" aria-label="Filter by status" className="mt-8 grid grid-cols-3 gap-2 sm:gap-4">
                  {FILTERS.map((f) => {
                     const { icon: Icon, caption, tint } = FILTER_STYLE[f];
                     return (
                        <button
                           key={f}
                           type="button"
                           aria-pressed={filter === f}
                           onClick={() => setFilter(f)}
                           className={`rounded-2xl border p-3 text-left transition sm:p-5 ${
                              filter === f
                                 ? "border-signal/60 bg-signal/10 shadow-[0_18px_50px_-30px_var(--color-signal)]"
                                 : "border-hair-strong bg-panel hover:border-white/25"
                           }`}
                        >
                           <span className="flex items-center justify-between gap-2">
                              <span className="text-[26px] font-semibold leading-none tracking-tight text-fg sm:text-[32px]">
                                 {projects.filter((p) => matchesFilter(p, f)).length}
                              </span>
                              <Icon className={`h-4 w-4 sm:h-5 sm:w-5 ${tint}`} />
                           </span>
                           <span className="mt-2 block text-[12px] text-mute sm:text-[13px]">{caption}</span>
                        </button>
                     );
                  })}
               </div>
            )}

            <div className="mt-6">
               {isLoading ? (
                  <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                     {[0, 1, 2].map((i) => (
                        <div key={i} className="h-[178px] animate-pulse rounded-xl border border-hair bg-panel" />
                     ))}
                  </div>
               ) : filtered.length > 0 ? (
                  <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                     {filtered.map((p) => (
                        <ProjectCard key={pick(p, "ID", "id")} project={p} />
                     ))}
                  </div>
               ) : searchQuery || filter !== "All" ? (
                  <EmptyState
                     icon={Search}
                     title="No matching projects"
                     body={searchQuery ? `Nothing matches "${searchQuery}" in this view.` : `No ${filter.toLowerCase()} projects right now.`}
                     action={
                        <button
                           onClick={() => {
                              setSearchQuery("");
                              setFilter("All");
                           }}
                           className="ui-btn-ghost px-3.5 py-2 text-[13px]"
                        >
                           Show all projects
                        </button>
                     }
                  />
               ) : (
                  <EmptyState
                     icon={Box}
                     title="Ship your first project"
                     body="Paste a repository URL, check the settings and deploy. Eazy-deploy builds your app and gives it an address."
                     action={createButton}
                  />
               )}
            </div>
         </main>
      </div>
   );
}
