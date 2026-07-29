import {
  ArrowRight,
  BadgeCheck,
  Banknote,
  Cloud,
  Code2,
  Copy,
  GitBranch,
  QrCode,
  ReceiptText,
  Server,
  ShieldCheck,
  Smartphone,
  Terminal,
  TestTube,
  Users,
  WalletCards,
  Workflow
} from "lucide-react";
import { Button } from "../components/ui/button";
import { Badge } from "../components/ui/badge";
import { Card, CardContent } from "../components/ui/card";
import { MarketingShell, Metric, PageHeader } from "../components/AppChrome";

type ProductKind = "qralias" | "menu";

const productCopy = {
  qralias: {
    eyebrow: "QR Alias",
    title: "Infraestructura simple para cobrar con un solo QR.",
    description:
      "Un SaaS para crear paginas de cobro sobrias, con alias copiables y enlaces directos a bancos o billeteras desde el celular.",
    primaryHref: "/qralias/login",
    primaryLabel: "Crear cuenta",
    icon: QrCode,
    stats: [
      ["Alias activos", "3"],
      ["Copiado", "1 toque"],
      ["QR fijo", "Siempre"]
    ]
  },
  menu: {
    eyebrow: "Menu al toque",
    title: "El mostrador digital para vender combos rapido.",
    description:
      "Una carta con identidad de fast food: combos visibles, promos con impacto, carrito simple y pedido listo para WhatsApp.",
    primaryHref: "/menu/login",
    primaryLabel: "Entrar al panel",
    secondaryHref: "/menu/employee/login",
    secondaryLabel: "Acceso empleado",
    icon: ReceiptText,
    stats: [
      ["Combo board", "Visible"],
      ["Ticket", "Simple"],
      ["Pedido", "1 mensaje"]
    ]
  }
} satisfies Record<ProductKind, unknown>;

export function ProductLanding({ product }: { product: ProductKind }) {
  const copy = productCopy[product];
  const Icon = copy.icon;

  return (
    <MarketingShell theme={product}>
      <main id="main-content" tabIndex={-1} className="container py-10 focus:outline-none md:py-16">
        <section className={product === "menu" ? "grid gap-10 lg:grid-cols-[0.95fr_1.05fr] lg:items-center" : "grid gap-10 lg:grid-cols-[1.05fr_0.95fr] lg:items-center"}>
          <div className={product === "menu" ? "lg:order-2" : ""}>
            {product === "menu" ? (
              <span className="menu-wordmark mb-5">
                <Icon className="mr-2 h-3.5 w-3.5" aria-hidden="true" />
                Menu al toque
              </span>
            ) : (
              <Badge variant="outline" className="mb-5">
                <Icon className="mr-2 h-3.5 w-3.5" aria-hidden="true" />
                {copy.eyebrow}
              </Badge>
            )}
            <h1 className={product === "menu" ? "max-w-4xl font-display text-4xl font-bold leading-tight md:text-6xl" : "max-w-4xl font-display text-4xl font-semibold leading-tight md:text-6xl"}>
              {copy.title}
            </h1>
            <p className={product === "menu" ? "mt-5 max-w-2xl text-xl font-semibold leading-8 text-muted-foreground" : "mt-5 max-w-2xl text-lg leading-8 text-muted-foreground"}>{copy.description}</p>
            <div className="mt-8 flex flex-col gap-3 sm:flex-row">
              <Button asChild size="lg">
                <a href={copy.primaryHref}>
                  {copy.primaryLabel}
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </a>
              </Button>
              {"secondaryHref" in copy && "secondaryLabel" in copy ? (
                <Button asChild variant="outline" size="lg">
                  <a href={copy.secondaryHref}>{copy.secondaryLabel}</a>
                </Button>
              ) : null}
            </div>
            <div className="mt-10 grid gap-5 sm:grid-cols-3">
              {copy.stats.map(([label, value]) => (
                <Metric key={label} label={label} value={value} />
              ))}
            </div>
          </div>

          <div className={product === "menu" ? "lg:order-1" : ""}>
            <ProductPreview product={product} />
          </div>
        </section>

        <section className="mt-16 border-t border-border pt-10">
          <PageHeader
            eyebrow="Flujo operativo"
            title={product === "menu" ? "Una experiencia de mostrador, no una planilla." : "Menos pasos, mas control."}
            description={
              product === "menu"
                ? "La pantalla publica se lee como un tablero de combos: precio grande, promo clara y accion de agregar siempre a mano."
                : "La interfaz prioriza acciones claras, estados visibles y una lectura rapida para operar todos los dias."
            }
          />
          <div className="mt-8 grid gap-4 md:grid-cols-3">
            {[
              product === "menu"
                ? ["Combo board", "Categorias y productos se muestran como un tablero de local rapido."]
                : ["Alta guiada", "Formularios compactos con validacion clara y mensajes de error visibles."],
              product === "menu"
                ? ["Ticket de pedido", "El carrito toma forma de ticket: cantidades, total y datos para enviar."]
                : ["Datos accionables", "Metricas y listas ordenadas para detectar que falta cargar o actualizar."],
              product === "menu"
                ? ["Promos con caracter", "Tags, precios y CTAs tienen suficiente presencia para vender."]
                : ["Mobile-first", "Experiencias publicas pensadas para quien paga o pide desde el telefono."]
            ].map(([title, text], index) => (
              <Card key={title}>
                <CardContent className={product === "menu" ? "p-5" : "p-5"}>
                  <span className="font-mono text-xs text-primary">0{index + 1}</span>
                  <h2 className={product === "menu" ? "mt-4 font-display text-3xl font-bold leading-none" : "mt-4 font-display text-xl font-semibold"}>{title}</h2>
                  <p className="mt-2 text-sm leading-6 text-muted-foreground">{text}</p>
                </CardContent>
              </Card>
            ))}
          </div>
        </section>
      </main>
    </MarketingShell>
  );
}

function ProductPreview({ product }: { product: ProductKind }) {
  if (product === "qralias") {
    return (
      <div className="surface-panel border-primary/35 p-5">
        <div className="flex items-center justify-between border-b border-border pb-4">
          <div>
            <p className="text-sm text-muted-foreground">Link publico</p>
            <h2 className="font-display text-xl font-semibold">sebarray.qr</h2>
          </div>
          <Badge>Activo</Badge>
        </div>
        <div className="mt-5 space-y-3">
          {[
            ["Mercado Pago", "sebarray.mp", WalletCards],
            ["Banco", "seba.banco", Banknote],
            ["CVU", "000000310001...", Copy]
          ].map(([label, value, Icon]) => (
            <div key={label as string} className="quiet-row">
              <div className="flex items-center gap-3">
                <span className="flex h-9 w-9 items-center justify-center rounded-md bg-muted">
                  <Icon className="h-4 w-4 text-primary" aria-hidden="true" />
                </span>
                <div>
                  <p className="text-sm font-semibold">{label as string}</p>
                  <p className="text-sm text-muted-foreground">{value as string}</p>
                </div>
              </div>
              <Button variant="outline" size="sm">Copiar</Button>
            </div>
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="fast-food-panel p-5">
      <div className="mb-5 flex items-center justify-between gap-3 border-b-2 border-border pb-4">
        <span className="menu-wordmark text-2xl">Menu al toque</span>
        <span className="menu-stamp">Orden #24</span>
      </div>
      <div className="menu-board">
        <div className="mb-4 flex items-center justify-between gap-4">
          <p className="font-display text-5xl font-bold leading-none">Combo board</p>
          <span className="rounded-md bg-secondary px-3 py-1 text-xs font-bold uppercase text-secondary-foreground">Hoy</span>
        </div>
        {[
          ["01", "Doble smash", "$9200"],
          ["02", "Papas cheddar", "$3100"],
          ["03", "Gaseosa grande", "$1800"]
        ].map(([number, label, price]) => (
          <div key={number} className="menu-board-row">
            <span className="font-mono text-xs text-secondary">{number}</span>
            <strong className="flex-1 text-sm">{label}</strong>
            <span className="font-display text-3xl leading-none text-secondary">{price}</span>
          </div>
        ))}
      </div>
      <div className="flex items-center justify-between border-b border-border pb-4">
        <div>
          <p className="mt-5 text-sm font-bold uppercase text-muted-foreground">Ticket en curso</p>
          <h2 className="font-display text-4xl font-bold leading-none">Delivery rapido</h2>
        </div>
        <Badge>4 combos</Badge>
      </div>
      <div className="mt-5 space-y-3">
        {[
          ["2 x Combo doble", "$9200"],
          ["1 x Papas cheddar", "$3100"],
          ["1 x Gaseosa", "$1800"]
        ].map(([label, price]) => (
          <div key={label} className="quiet-row">
            <span className="text-sm">{label}</span>
            <strong className="font-mono text-sm">{price}</strong>
          </div>
        ))}
      </div>
      <div className="mt-5 flex items-center justify-between rounded-md border-2 border-border bg-secondary p-4 text-secondary-foreground">
        <span className="text-sm text-muted-foreground">Total</span>
        <strong className="font-display text-4xl">$14100</strong>
      </div>
    </div>
  );
}

const kurokawaDisciplines = [
  {
    title: "Frontend",
    description: "Interfaces React y experiencias web cuidadas para usuarios reales.",
    icon: Code2
  },
  {
    title: "Backend",
    description: "APIs, integraciones, servicios transaccionales y dominio bien modelado.",
    icon: Server
  },
  {
    title: "Infraestructura",
    description: "Deploys, observabilidad, contenedores, cloud e IaC para operar sin improvisar.",
    icon: Cloud
  },
  {
    title: "QA",
    description: "Criterios de aceptacion, pruebas funcionales y regresion antes de producir.",
    icon: TestTube
  },
  {
    title: "Liderazgo",
    description: "Lideres de equipo que ordenan roadmap, delivery y comunicacion tecnica.",
    icon: Users
  }
];

const kurokawaProcess = [
  ["01", "Diagnostico", "Revisamos producto, stack, deuda tecnica y objetivo de negocio."],
  ["02", "Squad", "Armamos el equipo justo: front, back, infra, QA y liderazgo segun el caso."],
  ["03", "Ejecucion", "Trabajamos por entregas cortas, con trazabilidad, demos y criterio de calidad."],
  ["04", "Operacion", "Dejamos monitoreo, documentacion y handoff para que el producto siga vivo."]
];

export function KurokawaLanding() {
  return (
    <MarketingShell theme="kurokawa">
      <main id="main-content" tabIndex={-1} className="kuro-shell focus:outline-none">
        <section className="container grid gap-10 py-10 md:py-16 lg:grid-cols-[1.05fr_0.95fr] lg:items-center">
          <div>
            <Badge variant="outline" className="kuro-badge mb-5">
              <ShieldCheck className="mr-2 h-3.5 w-3.5" aria-hidden="true" />
              Kurokawa Software Factory
            </Badge>
            <h1 className="max-w-4xl font-display text-4xl font-semibold leading-tight md:text-6xl">
              Equipos tecnicos para llevar software serio a produccion.
            </h1>
            <p className="mt-5 max-w-2xl text-lg leading-8 text-muted-foreground">
              Sumamos especialistas en frontend, backend, infraestructura, QA y liderazgo tecnico para construir,
              estabilizar y escalar productos digitales con una operacion clara.
            </p>
            <div className="mt-8 flex flex-col gap-3 sm:flex-row sm:items-center">
              <Button asChild size="lg">
                <a href="mailto:yo@sebarray.tech?subject=Kurokawa%20Software%20Factory">
                  Hablar de un proyecto
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </a>
              </Button>
              <a
                className="inline-flex min-h-11 items-center rounded-md px-2 text-sm font-semibold text-muted-foreground underline-offset-4 hover:text-foreground hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                href="#capacidades"
              >
                Ver capacidades
              </a>
            </div>
            <div className="mt-10 grid gap-5 sm:grid-cols-3">
              <Metric label="disciplinas" value="5" />
              <Metric label="delivery" value="squad" />
              <Metric label="foco" value="prod" />
            </div>
          </div>

          <aside className="kuro-ops-panel" aria-label="Vista operativa del equipo Kurokawa">
            <div className="flex items-center justify-between gap-3 border-b border-border pb-4">
              <div>
                <p className="font-mono text-xs uppercase text-primary">Delivery room</p>
                <h2 className="mt-1 font-display text-2xl font-semibold">Squad activo</h2>
              </div>
              <span className="kuro-status">
                <span aria-hidden="true" />
                Online
              </span>
            </div>
            <div className="mt-5 grid gap-3">
              {kurokawaDisciplines.map(({ title, icon: Icon }) => (
                <div key={title} className="kuro-squad-row">
                  <span className="flex h-10 w-10 items-center justify-center rounded-md bg-muted">
                    <Icon className="h-4 w-4 text-primary" aria-hidden="true" />
                  </span>
                  <span className="flex-1 text-sm font-semibold">{title}</span>
                  <span className="font-mono text-xs text-muted-foreground">ready</span>
                </div>
              ))}
            </div>
            <div className="mt-5 grid gap-3 border-t border-border pt-5 sm:grid-cols-2">
              <div className="kuro-mini-panel">
                <Terminal className="h-4 w-4 text-primary" aria-hidden="true" />
                <p className="mt-3 font-mono text-xs text-muted-foreground">build pipeline</p>
                <strong className="mt-1 block text-sm">CI/CD + review</strong>
              </div>
              <div className="kuro-mini-panel">
                <GitBranch className="h-4 w-4 text-primary" aria-hidden="true" />
                <p className="mt-3 font-mono text-xs text-muted-foreground">delivery model</p>
                <strong className="mt-1 block text-sm">iterativo</strong>
              </div>
            </div>
          </aside>
        </section>

        <section id="capacidades" className="container border-t border-border py-12 md:py-16">
          <PageHeader
            eyebrow="Capacidades"
            title="Un equipo completo, sin mezclar responsabilidades."
            description="Cada rol tiene una responsabilidad clara: producto usable, servicios mantenibles, infraestructura estable, calidad medible y liderazgo para sostener el ritmo."
          />
          <div className="mt-8 grid gap-4 md:grid-cols-2 xl:grid-cols-5">
            {kurokawaDisciplines.map(({ title, description, icon: Icon }) => (
              <article key={title} className="kuro-capability">
                <Icon className="h-5 w-5 text-primary" aria-hidden="true" />
                <h2 className="mt-5 font-display text-xl font-semibold">{title}</h2>
                <p className="mt-2 text-sm leading-6 text-muted-foreground">{description}</p>
              </article>
            ))}
          </div>
        </section>

        <section className="container grid gap-8 border-t border-border py-12 md:py-16 lg:grid-cols-[0.85fr_1.15fr]">
          <div>
            <Badge variant="outline" className="kuro-badge mb-4">
              <Workflow className="mr-2 h-3.5 w-3.5" aria-hidden="true" />
              Metodo
            </Badge>
            <h2 className="font-display text-3xl font-semibold leading-tight md:text-5xl">
              Orden para entrar rapido, entregar claro y dejar base tecnica.
            </h2>
            <p className="mt-4 text-base leading-7 text-muted-foreground">
              Kurokawa no vende horas sueltas: arma capacidad tecnica alrededor de un resultado, con seguimiento,
              calidad y ownership.
            </p>
          </div>
          <div className="kuro-process-list">
            {kurokawaProcess.map(([number, title, text]) => (
              <article key={number} className="kuro-process-row">
                <span className="font-mono text-xs text-primary">{number}</span>
                <div>
                  <h3 className="font-display text-xl font-semibold">{title}</h3>
                  <p className="mt-1 text-sm leading-6 text-muted-foreground">{text}</p>
                </div>
              </article>
            ))}
          </div>
        </section>
      </main>
    </MarketingShell>
  );
}

export function PortfolioPage() {
  return (
    <MarketingShell>
      <main id="main-content" tabIndex={-1} className="container py-10 focus:outline-none md:py-16">
        <PageHeader
          eyebrow="Backend fintech"
          title="Sebastian de Mello, software engineer para sistemas transaccionales."
          description="Construyo servicios en Go, APIs bancarias, integraciones de pago e infraestructura productiva para equipos que necesitan operar con claridad."
          action={
            <>
              <Button asChild>
                <a href="mailto:yo@sebarray.tech">Contactar</a>
              </Button>
              <Button asChild variant="outline">
                <a href="tel:+541132120111">
                  <Smartphone className="mr-2 h-4 w-4" aria-hidden="true" />
                  +54 11 3212-0111
                </a>
              </Button>
            </>
          }
        />
        <section className="mt-10 grid gap-5 lg:grid-cols-[0.9fr_1.1fr]">
          <Card>
            <CardContent className="p-6">
              <Badge className="mb-5">Disponible</Badge>
              <h2 className="font-display text-2xl font-semibold">Go, AWS, Kubernetes y producto fintech.</h2>
              <p className="mt-4 leading-7 text-muted-foreground">
                Mas de 5 anios desarrollando servicios backend para pagos, banca, mensajeria financiera, APIs e infraestructura como codigo.
              </p>
              <div className="mt-6 grid gap-5 sm:grid-cols-3">
                <Metric label="produccion" value="5+" />
                <Metric label="stack principal" value="Go" />
                <Metric label="foco" value="Fintech" />
              </div>
            </CardContent>
          </Card>
          <div className="grid gap-4">
            {[
              ["PayPaga", "Microservicios Go, Kubernetes e integraciones Pay-In/Pay-Out."],
              ["Uala", "Servicios serverless AWS, migraciones y flujos transaccionales."],
              ["Wiselink", "Arquitectura backend escalable, Terraform y estandares tecnicos."],
              ["Landscape Chile", "APIs bancarias, ISO 8583 y servicios sobre Kubernetes."]
            ].map(([company, text]) => (
              <div key={company} className="quiet-row">
                <div>
                  <h3 className="font-display text-lg font-semibold">{company}</h3>
                  <p className="text-sm text-muted-foreground">{text}</p>
                </div>
                <Badge variant="outline">
                  <BadgeCheck className="mr-1 h-3.5 w-3.5" aria-hidden="true" />
                  exp
                </Badge>
              </div>
            ))}
          </div>
        </section>
        <section className="mt-12 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {["Go", "AWS", "Kubernetes", "Terraform", "DynamoDB", "SQS", "ISO 8583", "Next.js"].map((skill) => (
            <div key={skill} className="rounded-md border border-border bg-card px-4 py-3 font-mono text-sm text-muted-foreground">
              {skill}
            </div>
          ))}
        </section>
      </main>
    </MarketingShell>
  );
}

export function NotFoundPage() {
  return (
    <MarketingShell>
      <main id="main-content" tabIndex={-1} className="container py-16 focus:outline-none">
        <PageHeader title="Pantalla no encontrada" description="La ruta no tiene una vista React asociada." />
        <Button asChild className="mt-8">
          <a href="/">
            Volver al inicio
            <Smartphone className="h-4 w-4" aria-hidden="true" />
          </a>
        </Button>
      </main>
    </MarketingShell>
  );
}
