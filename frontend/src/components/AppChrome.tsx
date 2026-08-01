import type React from "react";
import { useEffect, useState } from "react";
import { ArrowUpRight, LogOut, Moon, ShieldCheck, Sun } from "lucide-react";
import { Button } from "./ui/button";
import { Badge } from "./ui/badge";
import { cn } from "../lib/utils";

type NavLink = {
  href: string;
  label: string;
  shortLabel?: string;
};

export type ProductTheme = "qralias" | "menu" | "kurokawa";
export type ThemeMode = "light" | "dark";

const themeModeStorageKey = "sebarray:theme-mode";

const navLinks: NavLink[] = [
  { href: "/qralias", label: "QR Alias", shortLabel: "QR" },
  { href: "/menu", label: "Menu al toque", shortLabel: "Menu" },
  { href: "/kurokawa", label: "Kurokawa" }
];

function readInitialThemeMode(): ThemeMode {
  if (typeof window === "undefined") {
    return "dark";
  }
  const saved = window.localStorage.getItem(themeModeStorageKey);
  if (saved === "light" || saved === "dark") {
    return saved;
  }
  return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

export function useThemeMode() {
  const [mode, setMode] = useState<ThemeMode>(readInitialThemeMode);

  useEffect(() => {
    window.localStorage.setItem(themeModeStorageKey, mode);
    document.documentElement.dataset.themeMode = mode;
  }, [mode]);

  return {
    mode,
    toggleMode: () => setMode((current) => (current === "dark" ? "light" : "dark"))
  };
}

export function productThemeClass(theme: ProductTheme, mode: ThemeMode) {
  return cn(
    theme === "menu" ? "theme-menu" : theme === "kurokawa" ? "theme-kurokawa" : "theme-qralias",
    mode === "dark" ? "mode-dark" : "mode-light"
  );
}

export function ThemeToggle({ mode, onToggle }: { mode: ThemeMode; onToggle: () => void }) {
  const nextMode = mode === "dark" ? "claro" : "oscuro";
  return (
    <Button
      type="button"
      variant="outline"
      size="icon"
      onClick={onToggle}
      aria-label={`Activar modo ${nextMode}`}
      title={`Modo ${nextMode}`}
    >
      {mode === "dark" ? <Sun className="h-4 w-4" aria-hidden="true" /> : <Moon className="h-4 w-4" aria-hidden="true" />}
    </Button>
  );
}

export function TopNav({
  onLogout,
  compact = false,
  mode,
  onToggleMode
}: {
  onLogout?: () => void;
  compact?: boolean;
  mode?: ThemeMode;
  onToggleMode?: () => void;
}) {
  return (
    <header className="sticky top-0 z-40 border-b border-border bg-background">
      <a href="#main-content" className="skip-link">
        Saltar al contenido
      </a>
      <div className="container flex min-h-16 items-center justify-between gap-4">
        <a className="flex items-center gap-3 font-display text-sm font-semibold tracking-normal text-foreground" href="/">
          <span className="flex h-8 w-8 items-center justify-center rounded-md border border-border bg-card text-primary">S</span>
          <span className={cn(compact ? "hidden lg:inline" : "hidden sm:inline")}>Sebarray Tech</span>
        </a>
        <nav className="flex min-w-0 items-center gap-2 overflow-x-auto" aria-label="Navegacion principal">
          {navLinks.map((link) => (
            <a
              key={link.href}
              className="rounded-md px-2 py-2 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring sm:px-3"
              href={link.href}
            >
              {link.shortLabel ? (
                <>
                  <span className="sm:hidden">{link.shortLabel}</span>
                  <span className="hidden sm:inline">{link.label}</span>
                </>
              ) : (
                link.label
              )}
            </a>
          ))}
          {mode && onToggleMode ? <ThemeToggle mode={mode} onToggle={onToggleMode} /> : null}
          {onLogout ? (
            <Button variant="ghost" size="sm" onClick={onLogout}>
              <LogOut className="h-4 w-4" aria-hidden="true" />
              Salir
            </Button>
          ) : null}
        </nav>
      </div>
    </header>
  );
}

function shellThemeClass(theme: ProductTheme | undefined, mode: ThemeMode) {
  if (!theme) {
    return "";
  }
  return productThemeClass(theme, mode);
}

export function MarketingShell({ children, theme }: { children: React.ReactNode; theme?: ProductTheme }) {
  const { mode, toggleMode } = useThemeMode();
  return (
    <div className={cn("min-h-dvh bg-background text-foreground", shellThemeClass(theme, mode))}>
      <TopNav mode={theme ? mode : undefined} onToggleMode={theme ? toggleMode : undefined} />
      {children}
    </div>
  );
}

export function PageHeader({
  eyebrow,
  title,
  description,
  action
}: {
  eyebrow?: string;
  title: string;
  description?: string;
  action?: React.ReactNode;
}) {
  return (
    <div className="flex flex-col justify-between gap-5 border-b border-border pb-6 md:flex-row md:items-end">
      <div className="max-w-3xl">
        {eyebrow ? (
          <p className="mb-3 flex items-center gap-2 text-xs font-semibold uppercase tracking-[0.18em] text-primary">
            <ShieldCheck className="h-4 w-4" aria-hidden="true" />
            {eyebrow}
          </p>
        ) : null}
        <h1 className="font-display text-3xl font-semibold leading-tight text-foreground md:text-5xl">{title}</h1>
        {description ? <p className="mt-3 text-base leading-7 text-muted-foreground">{description}</p> : null}
      </div>
      {action ? <div className="flex shrink-0 items-center gap-2">{action}</div> : null}
    </div>
  );
}

export function DashboardShell({
  children,
  user,
  onLogout,
  theme
}: {
  children: React.ReactNode;
  user?: string;
  onLogout: () => void;
  theme?: ProductTheme;
}) {
  const { mode, toggleMode } = useThemeMode();
  return (
    <div className={cn("min-h-dvh bg-background text-foreground", shellThemeClass(theme, mode))}>
      <TopNav onLogout={onLogout} compact mode={theme ? mode : undefined} onToggleMode={theme ? toggleMode : undefined} />
      <main id="main-content" tabIndex={-1} className="container py-8 focus:outline-none">
        <div className="mb-6 flex min-w-0 items-center justify-between gap-3">
          <Badge variant="outline" className="shrink-0">{theme === "menu" ? "Mostrador digital" : theme === "kurokawa" ? "Software factory" : "Fintech console"}</Badge>
          {user ? <span className="min-w-0 truncate text-right text-sm text-muted-foreground">{user}</span> : null}
        </div>
        {children}
      </main>
    </div>
  );
}

export function EmptyState({
  title,
  description,
  action
}: {
  title: string;
  description?: string;
  action?: React.ReactNode;
}) {
  return (
    <div className="rounded-lg border border-dashed border-border bg-card/55 p-6 text-center">
      <h3 className="font-display text-lg font-semibold">{title}</h3>
      {description ? <p className="mx-auto mt-2 max-w-md text-sm text-muted-foreground">{description}</p> : null}
      {action ? <div className="mt-4">{action}</div> : null}
    </div>
  );
}

export function FormMessage({ message, tone }: { message?: string; tone?: "error" | "success" | "muted" }) {
  if (!message) {
    return <p className="min-h-5 text-sm text-muted-foreground" aria-live="polite" />;
  }
  return (
    <p
      className={cn(
        "min-h-5 text-sm",
        tone === "error" && "text-destructive",
        tone === "success" && "text-primary",
        (!tone || tone === "muted") && "text-muted-foreground"
      )}
      aria-live="polite"
      aria-atomic="true"
      role={tone === "error" ? "alert" : "status"}
    >
      {message}
    </p>
  );
}

export function LoadingState({ label = "Cargando..." }: { label?: string }) {
  return (
    <div className="surface-panel space-y-3 p-6" role="status" aria-live="polite" aria-label={label}>
      <div className="skeleton-line h-4 w-36" />
      <div className="skeleton-line h-4 w-full" />
      <div className="skeleton-line h-4 w-2/3" />
      <span className="sr-only">{label}</span>
    </div>
  );
}

export function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="border-l border-border pl-4">
      <strong className="block font-display text-2xl font-semibold">{value}</strong>
      <span className="text-sm text-muted-foreground">{label}</span>
    </div>
  );
}

export function InlineLink({ href, children }: { href: string; children: React.ReactNode }) {
  return (
    <a
      href={href}
      className="inline-flex items-center gap-1 text-sm font-semibold text-primary underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      target={href.startsWith("http") ? "_blank" : undefined}
      rel={href.startsWith("http") ? "noreferrer" : undefined}
    >
      {children}
      <ArrowUpRight className="h-3.5 w-3.5" aria-hidden="true" />
    </a>
  );
}
