import type React from "react";
import { useState } from "react";
import { Eye, EyeOff, LockKeyhole, UserRound } from "lucide-react";
import { AuthProps } from "../lib/types";
import { publicRequest } from "../lib/api";
import { MarketingShell, PageHeader, FormMessage } from "../components/AppChrome";
import { Button } from "../components/ui/button";
import { Card, CardContent } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";

type MessageState = {
  text: string;
  tone: "error" | "success" | "muted";
};

export function AuthPage({ props }: { props: AuthProps }) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState<MessageState>({ text: "", tone: "muted" });

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    setLoading(true);
    setMessage({ text: "", tone: "muted" });

    try {
      const endpoint = mode === "login" ? props.LoginEndpoint : props.RegisterEndpoint;
      const response = await publicRequest<{ token: string }>(endpoint, {
        method: "POST",
        body: JSON.stringify({
          email: String(data.get("email") || "").trim(),
          password: String(data.get("password") || "")
        })
      });
      localStorage.setItem(props.StorageKey, response.token);
      setMessage({ text: mode === "login" ? "Sesion iniciada." : "Usuario creado.", tone: "success" });
      const next = new URLSearchParams(window.location.search).get("next") || props.HomePath;
      window.setTimeout(() => window.location.assign(next), 350);
    } catch {
      setMessage({
        text: mode === "login" ? "No pudimos iniciar sesion con esos datos." : "No pudimos crear el usuario.",
        tone: "error"
      });
    } finally {
      setLoading(false);
    }
  }

  const isMenu = props.Product === "menu";

  return (
    <MarketingShell theme={props.Product}>
      <main id="main-content" tabIndex={-1} className="container grid min-h-[calc(100dvh-4rem)] gap-10 py-10 focus:outline-none lg:grid-cols-[0.95fr_0.75fr] lg:items-center">
        <PageHeader
          eyebrow={isMenu ? "Menu al toque" : props.ProductName}
          title={isMenu ? "Panel de mostrador para vender mas rapido." : props.Title}
          description={isMenu ? "Carga comercios, combos, promos e imagenes con una experiencia pensada para locales de comida rapida." : props.Description}
        />
        <Card className={isMenu ? "menu-ticket" : ""}>
          <CardContent className="p-6">
            <div className="mb-6 flex items-center justify-between gap-3">
              <div>
                <h2 className={isMenu ? "font-display text-5xl font-bold leading-none" : "font-display text-2xl font-semibold"}>{mode === "login" ? "Ingresar" : "Crear usuario"}</h2>
                <p className="mt-1 text-sm text-muted-foreground">
                  {mode === "login" ? (isMenu ? "Abrir turno y operar el mostrador." : "Usa tu cuenta del producto.") : "Alta rapida para empezar a operar."}
                </p>
              </div>
              <Button type="button" variant="ghost" onClick={() => setMode(mode === "login" ? "register" : "login")}>
                {mode === "login" ? "Crear" : "Ingresar"}
              </Button>
            </div>
            <form className="space-y-5" onSubmit={onSubmit}>
              <div className="space-y-2">
                <Label htmlFor="email">
                  Email <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                </Label>
                <div className="relative">
                  <UserRound className="pointer-events-none absolute left-3 top-3 h-4 w-4 text-muted-foreground" aria-hidden="true" />
                  <Input id="email" name="email" type="email" autoComplete="email" required className="pl-9" placeholder="tu@email.com" />
                </div>
              </div>
              <div className="space-y-2">
                <Label htmlFor="password">
                  Password <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                </Label>
                <div className="relative">
                  <LockKeyhole className="pointer-events-none absolute left-3 top-3 h-4 w-4 text-muted-foreground" aria-hidden="true" />
                  <Input id="password" name="password" type={showPassword ? "text" : "password"} autoComplete={mode === "login" ? "current-password" : "new-password"} required minLength={8} className="pl-9 pr-12" placeholder="********" />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="absolute right-0 top-0"
                    onClick={() => setShowPassword((current) => !current)}
                    aria-label={showPassword ? "Ocultar password" : "Mostrar password"}
                  >
                    {showPassword ? <EyeOff className="h-4 w-4" aria-hidden="true" /> : <Eye className="h-4 w-4" aria-hidden="true" />}
                  </Button>
                </div>
              </div>
              <FormMessage message={message.text} tone={message.tone} />
              <Button type="submit" className="w-full" disabled={loading}>
                {loading ? "Procesando..." : mode === "login" ? "Ingresar" : "Crear usuario"}
              </Button>
              <Button asChild variant="outline" className="w-full">
                <a href={props.LandingPath}>Volver</a>
              </Button>
            </form>
          </CardContent>
        </Card>
      </main>
    </MarketingShell>
  );
}

export function EmployeeLoginPage() {
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState<MessageState>({ text: "", tone: "muted" });
  const [showPassword, setShowPassword] = useState(false);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    setLoading(true);
    setMessage({ text: "", tone: "muted" });

    try {
      const response = await publicRequest<{ token: string }>("/menu/api/employee/login", {
        method: "POST",
        body: JSON.stringify({
          username: String(data.get("username") || "").trim(),
          password: String(data.get("password") || "")
        })
      });
      localStorage.setItem("menu:token", response.token);
      setMessage({ text: "Sesion iniciada.", tone: "success" });
      window.setTimeout(() => window.location.assign("/menu/user"), 350);
    } catch {
      setMessage({ text: "No pudimos iniciar sesion con esos datos.", tone: "error" });
    } finally {
      setLoading(false);
    }
  }

  return (
    <MarketingShell theme="menu">
      <main id="main-content" tabIndex={-1} className="container grid min-h-[calc(100dvh-4rem)] gap-10 py-10 focus:outline-none lg:grid-cols-[0.95fr_0.75fr] lg:items-center">
        <PageHeader
          eyebrow="Menu al toque"
          title="Acceso de mostrador para empleados."
          description="Los empleados pueden agregar, editar y eliminar items sin usar email."
        />
        <Card className="menu-ticket">
          <CardContent className="p-6">
            <div className="mb-6 flex items-center justify-between border-b-2 border-border pb-4">
              <h2 className="font-display text-5xl font-bold leading-none">Turno</h2>
              <span className="menu-stamp">Empleado</span>
            </div>
            <form className="space-y-5" onSubmit={onSubmit}>
              <div className="space-y-2">
                <Label htmlFor="username">
                  Usuario <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                </Label>
                <Input id="username" name="username" autoComplete="username" required minLength={3} placeholder="caja_turno_noche" />
              </div>
              <div className="space-y-2">
                <Label htmlFor="password">
                  Password <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                </Label>
                <div className="relative">
                  <Input id="password" name="password" type={showPassword ? "text" : "password"} autoComplete="current-password" required minLength={8} className="pr-12" placeholder="********" />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="absolute right-0 top-0"
                    onClick={() => setShowPassword((current) => !current)}
                    aria-label={showPassword ? "Ocultar password" : "Mostrar password"}
                  >
                    {showPassword ? <EyeOff className="h-4 w-4" aria-hidden="true" /> : <Eye className="h-4 w-4" aria-hidden="true" />}
                  </Button>
                </div>
              </div>
              <FormMessage message={message.text} tone={message.tone} />
              <Button className="w-full" disabled={loading}>{loading ? "Ingresando..." : "Ingresar"}</Button>
              <Button asChild variant="outline" className="w-full">
                <a href="/menu/login">Ingresar como duenio</a>
              </Button>
            </form>
          </CardContent>
        </Card>
      </main>
    </MarketingShell>
  );
}
