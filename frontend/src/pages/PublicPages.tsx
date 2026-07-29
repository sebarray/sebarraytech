import type React from "react";
import { useEffect, useMemo, useRef, useState } from "react";
import { Check, ChevronDown, Clock, Copy, Download, ExternalLink, ImagePlus, Minus, Plus, Send, ShoppingCart, Trash2, X } from "lucide-react";
import type { Alias, ProcessedImage, PublicMenu, PublicQRPage, Receipt } from "../lib/types";
import { absoluteURL, cn, copyTextToClipboard, formatBytes, money } from "../lib/utils";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardContent } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";
import { Textarea } from "../components/ui/textarea";
import { EmptyState, ThemeToggle, productThemeClass, useThemeMode } from "../components/AppChrome";

export function QRAliasPublicPage({ page }: { page: PublicQRPage }) {
  const [copied, setCopied] = useState("");
  const [paymentAppAlias, setPaymentAppAlias] = useState<Alias | null>(null);
  const [copyError, setCopyError] = useState("");
  const [receiptProcessed, setReceiptProcessed] = useState<ProcessedImage | null>(null);
  const [receiptError, setReceiptError] = useState("");
  const [receiptMessage, setReceiptMessage] = useState("");
  const [receiptPhoneCopied, setReceiptPhoneCopied] = useState(false);
  const [receiptBusy, setReceiptBusy] = useState(false);
  const [receiptLink, setReceiptLink] = useState("");
  const { mode, toggleMode } = useThemeMode();
  const receiptWhatsappPhone = page.page.whatsapp_phone.trim();

  async function copy(alias: Alias) {
    const didCopy = await copyTextToClipboard(alias.copy_value);
    if (didCopy) {
      setCopied(alias.copy_value);
      setCopyError("");
      window.setTimeout(() => setCopied(""), 1300);
    } else {
      setCopyError("No pudimos copiar automaticamente. Mantené presionado el alias para copiarlo.");
    }
    setPaymentAppAlias(alias);
  }

  function closePaymentApps() {
    setPaymentAppAlias(null);
    setCopyError("");
  }

  function openPaymentApp(app: PaymentAppLink) {
    const fallbackURL = /Android/i.test(navigator.userAgent) ? app.androidStoreURL : app.fallbackURL;
    const startedAt = Date.now();
    window.location.href = app.deepLink;

    window.setTimeout(() => {
      if (document.visibilityState === "visible" && Date.now() - startedAt < 2200) {
        window.location.href = fallbackURL;
      }
    }, 900);
  }

  async function selectReceiptImage(event: React.ChangeEvent<HTMLInputElement>) {
    const input = event.currentTarget;
    const file = input.files?.[0] || null;
    setReceiptMessage("");
    setReceiptLink("");

    if (!file) {
      clearReceiptProcessed();
      setReceiptError("");
      return;
    }

    const error = await validateReceiptImage(file);
    if (error) {
      input.value = "";
      clearReceiptProcessed();
      setReceiptError(error);
      return;
    }

    if (!window.ImageUploadPipeline) {
      input.value = "";
      clearReceiptProcessed();
      setReceiptError("No esta disponible el optimizador de imagenes.");
      return;
    }

    try {
      const processed = await window.ImageUploadPipeline.processImageFile(file);
      setReceiptProcessed((current) => {
        if (current?.previewUrl) URL.revokeObjectURL(current.previewUrl);
        return processed;
      });
      setReceiptError("");
    } catch {
      input.value = "";
      clearReceiptProcessed();
      setReceiptError("No pudimos procesar la imagen. Usa JPG, PNG o WebP menor a 10 MB.");
    }
  }

  async function uploadReceiptAndOpenWhatsApp() {
    setReceiptMessage("");
    setReceiptLink("");

    if (!receiptWhatsappPhone) {
      setReceiptError("Esta pagina no tiene WhatsApp de comprobantes cargado.");
      return;
    }

    if (!receiptProcessed) {
      setReceiptError("No se seleccionó una imagen.");
      return;
    }

    if (!window.ImageUploadPipeline) {
      setReceiptError("No esta disponible el optimizador de imagenes.");
      return;
    }

    const whatsappURL = buildWhatsAppReceiptURL(receiptWhatsappPhone, "");
    if (!whatsappURL) {
      setReceiptError("El WhatsApp cargado no parece valido.");
      return;
    }

    setReceiptBusy(true);
    setReceiptError("");
    try {
      const receipt = await window.ImageUploadPipeline.uploadProcessedImage<Receipt>(receiptProcessed, {
        presignEndpoint: `/qralias/api/public/pages/${page.page.public_id}/receipts/uploads`,
        uploadEndpoint: (uploadID) => `/qralias/api/public/pages/${page.page.public_id}/receipts/uploads/${uploadID}/object`,
        completeEndpoint: (uploadID) => `/qralias/api/public/pages/${page.page.public_id}/receipts/uploads/${uploadID}/complete`
      });
      const receiptURL = absoluteURL(receipt.public_url);
      const message = receiptWhatsAppMessage(receiptURL);
      await copyTextToClipboard(message);
      setReceiptLink(receiptURL);
      setReceiptMessage("Comprobante cargado. El mensaje quedo copiado y se abre WhatsApp con el link temporal.");
      window.location.href = buildWhatsAppReceiptURL(receiptWhatsappPhone, message) || whatsappURL;
    } catch (error) {
      setReceiptError(receiptUploadErrorMessage(error));
    } finally {
      setReceiptBusy(false);
    }
  }

  function clearReceiptProcessed() {
    setReceiptProcessed((current) => {
      if (current?.previewUrl) URL.revokeObjectURL(current.previewUrl);
      return null;
    });
  }

  async function copyReceiptPhone() {
    if (!receiptWhatsappPhone) return;

    const didCopy = await copyTextToClipboard(receiptWhatsappPhone);
    if (didCopy) {
      setReceiptPhoneCopied(true);
      setReceiptError("");
      setReceiptMessage("WhatsApp de comprobantes copiado.");
      window.setTimeout(() => setReceiptPhoneCopied(false), 1300);
      return;
    }

    setReceiptMessage("");
    setReceiptError("No pudimos copiar el WhatsApp. Copialo manualmente.");
  }

  useEffect(() => () => {
    if (receiptProcessed?.previewUrl) URL.revokeObjectURL(receiptProcessed.previewUrl);
  }, [receiptProcessed?.previewUrl]);

  useEffect(() => {
    if (!paymentAppAlias) return;
    function closeOnEscape(event: KeyboardEvent) {
      if (event.key === "Escape") closePaymentApps();
    }
    document.addEventListener("keydown", closeOnEscape);
    return () => document.removeEventListener("keydown", closeOnEscape);
  }, [paymentAppAlias]);

  return (
    <main className={cn(productThemeClass("qralias", mode), "min-h-dvh bg-background text-foreground")}>
      <section className="container max-w-2xl py-10">
        <div className="mb-4 flex justify-end">
          <ThemeToggle mode={mode} onToggle={toggleMode} />
        </div>
        <div className="mb-8 border-b border-border pb-6">
          <Badge variant="outline">QR Alias</Badge>
          <h1 className="mt-4 font-display text-4xl font-semibold">{page.page.title}</h1>
          {page.page.description ? <p className="mt-3 text-muted-foreground">{page.page.description}</p> : null}
        </div>
        <div className="space-y-3">
          {page.aliases.length ? (
            page.aliases.map((alias) => (
              <article key={alias.id} className="surface-panel p-4">
                <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
                  <div>
                    <h2 className="font-display text-xl font-semibold">{alias.label}</h2>
                    <p className="mt-1 break-all font-mono text-sm text-muted-foreground">{alias.copy_value}</p>
                  </div>
                  <div className="grid grid-cols-2 gap-2 sm:flex">
                    <Button variant="outline" onClick={() => void copy(alias)}>
                      {copied === alias.copy_value ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
                      {copied === alias.copy_value ? "Copiado" : "Copiar"}
                    </Button>
                    {alias.deep_link_url ? (
                      <Button asChild>
                        <a href={alias.deep_link_url} target="_blank" rel="noreferrer">
                          <ExternalLink className="h-4 w-4" aria-hidden="true" />
                          Abrir
                        </a>
                      </Button>
                    ) : null}
                  </div>
                </div>
              </article>
            ))
          ) : (
            <EmptyState title="Todavia no hay alias cargados." />
          )}
        </div>
        {paymentAppAlias ? (
          <div className="qr-modal-backdrop" role="presentation" onMouseDown={closePaymentApps}>
            <section
              className="qr-modal max-h-[88dvh] overflow-y-auto"
              role="dialog"
              aria-modal="true"
              aria-labelledby="payment-app-title"
              onMouseDown={(event) => event.stopPropagation()}
            >
              <div className="flex items-start justify-between gap-3">
                <div>
                  <p className="text-xs font-semibold uppercase text-primary">Alias copiado</p>
                  <h2 id="payment-app-title" className="mt-1 font-display text-2xl font-semibold">Abrir app de pago</h2>
                  <p className="mt-2 break-all font-mono text-sm text-muted-foreground">{paymentAppAlias.copy_value}</p>
                </div>
                <Button variant="ghost" size="icon" onClick={closePaymentApps} aria-label="Cerrar listado de apps">
                  <X className="h-4 w-4" aria-hidden="true" />
                </Button>
              </div>

              {copyError ? (
                <p className="mt-4 rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive" role="alert">
                  {copyError}
                </p>
              ) : null}

              <div className="mt-5 grid gap-2">
                {paymentAppLinks.map((app) => (
                  <Button
                    key={app.name}
                    type="button"
                    variant="outline"
                    className="w-full justify-between"
                    onClick={() => openPaymentApp(app)}
                  >
                    <span>{app.name}</span>
                    <ExternalLink className="h-4 w-4" aria-hidden="true" />
                  </Button>
                ))}
              </div>
            </section>
          </div>
        ) : null}
        <section className="mt-8 border-t border-border pt-6" aria-labelledby="receipt-share-title">
          <div className="space-y-4">
            <div>
              <h2 id="receipt-share-title" className="font-display text-2xl font-semibold">Comprobante de pago</h2>
              <p className="mt-2 text-sm text-muted-foreground">
                Se sube de forma temporal y se comparte por WhatsApp como link. Vence en 5 horas.
              </p>
            </div>

            <div className="rounded-md border border-border bg-card px-3 py-3 text-sm text-muted-foreground">
              {receiptWhatsappPhone ? (
                <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                  <p>
                    WhatsApp de comprobantes: <span className="font-semibold text-foreground">{receiptWhatsappPhone}</span>
                  </p>
                  <Button type="button" variant="outline" size="sm" onClick={() => void copyReceiptPhone()}>
                    {receiptPhoneCopied ? <Check className="h-4 w-4" aria-hidden="true" /> : <Copy className="h-4 w-4" aria-hidden="true" />}
                    {receiptPhoneCopied ? "Copiado" : "Copiar numero"}
                  </Button>
                </div>
              ) : (
                <p>Esta pagina todavia no tiene WhatsApp de comprobantes cargado.</p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="receipt_image">Imagen del comprobante</Label>
              <Input
                id="receipt_image"
                type="file"
                accept="image/jpeg,image/png,image/webp"
                onChange={selectReceiptImage}
              />
            </div>

            {receiptProcessed ? (
              <figure className="overflow-hidden rounded-lg border border-border bg-card">
                <img
                  className="max-h-80 w-full object-contain"
                  src={receiptProcessed.previewUrl}
                  alt="Vista previa del comprobante optimizado"
                />
                <figcaption className="border-t border-border px-3 py-2 text-xs text-muted-foreground">
                  {receiptProcessed.originalName} · Original {formatBytes(receiptProcessed.originalSize)} · Final {formatBytes(receiptProcessed.size)}
                  {" · "}
                  {receiptProcessed.width}x{receiptProcessed.height}px
                </figcaption>
              </figure>
            ) : (
              <div className="flex min-h-40 items-center justify-center rounded-lg border border-dashed border-border bg-card text-center text-sm text-muted-foreground">
                <div>
                  <ImagePlus className="mx-auto mb-2 h-7 w-7" aria-hidden="true" />
                  <p>Vista previa del comprobante</p>
                </div>
              </div>
            )}

            {receiptError ? (
              <p className="rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive" role="alert">
                {receiptError}
              </p>
            ) : null}
            {receiptMessage ? (
              <p className="rounded-md border border-primary/30 bg-primary/10 px-3 py-2 text-sm text-foreground" role="status">
                {receiptMessage}
              </p>
            ) : null}
            {receiptLink ? (
              <div className="rounded-md border border-border bg-card px-3 py-3 text-sm">
                <p className="font-semibold text-foreground">Link del comprobante</p>
                <a className="mt-1 block break-all text-primary" href={receiptLink} target="_blank" rel="noreferrer">
                  {receiptLink}
                </a>
              </div>
            ) : null}

            <Button
              className="w-full"
              disabled={receiptBusy || !receiptProcessed}
              aria-busy={receiptBusy}
              onClick={() => void uploadReceiptAndOpenWhatsApp()}
            >
              <Send className="h-4 w-4" aria-hidden="true" />
              {receiptBusy ? "Subiendo comprobante..." : "Subir y enviar link por WhatsApp"}
            </Button>
          </div>
        </section>
      </section>
    </main>
  );
}

export function QRAliasReceiptPage({ receipt }: { receipt: Receipt }) {
  const { mode, toggleMode } = useThemeMode();
  const expiresAt = formatDateTime(receipt.expires_at);

  return (
    <main className={cn(productThemeClass("qralias", mode), "min-h-dvh bg-background text-foreground")}>
      <section className="container max-w-2xl py-10">
        <div className="mb-4 flex justify-end">
          <ThemeToggle mode={mode} onToggle={toggleMode} />
        </div>

        <div className="mb-6 border-b border-border pb-6">
          <Badge variant="outline">Comprobante QR Alias</Badge>
          <h1 className="mt-4 font-display text-4xl font-semibold">Comprobante de pago</h1>
          <p className="mt-3 text-muted-foreground">{receipt.page_title}</p>
          <p className="mt-3 flex items-center gap-2 text-sm text-muted-foreground">
            <Clock className="h-4 w-4" aria-hidden="true" />
            Disponible hasta {expiresAt}
          </p>
        </div>

        <figure className="overflow-hidden rounded-lg border border-border bg-card">
          <img
            className="max-h-[70dvh] w-full object-contain"
            src={receipt.image_url}
            alt="Comprobante de pago"
          />
          <figcaption className="border-t border-border px-3 py-2 text-xs text-muted-foreground">
            {receipt.original_name} · {formatBytes(receipt.size_bytes)} · {receipt.width}x{receipt.height}px
          </figcaption>
        </figure>

        <div className="mt-5 grid gap-3 sm:grid-cols-2">
          <Button asChild>
            <a href={receipt.download_url}>
              <Download className="h-4 w-4" aria-hidden="true" />
              Descargar
            </a>
          </Button>
          <Button asChild variant="outline">
            <a href={`/qralias/${receipt.page_public_id}`}>
              <ExternalLink className="h-4 w-4" aria-hidden="true" />
              Ver pagina de cobro
            </a>
          </Button>
        </div>
      </section>
    </main>
  );
}

type PaymentAppLink = {
  name: string;
  deepLink: string;
  androidStoreURL: string;
  fallbackURL: string;
};

const paymentAppLinks: PaymentAppLink[] = [
  {
    name: "Mercado Pago",
    deepLink: "mercadopago://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=com.mercadopago.wallet",
    fallbackURL: "https://www.mercadopago.com.ar/"
  },
  {
    name: "MODO",
    deepLink: "modo://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=com.playdigital.modo",
    fallbackURL: "https://www.modo.com.ar/"
  },
  {
    name: "Ualá",
    deepLink: "uala://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=ar.com.bancar.uala",
    fallbackURL: "https://www.ua.la/"
  },
  {
    name: "Naranja X",
    deepLink: "naranjax://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=com.tarjetanaranja.ncuenta",
    fallbackURL: "https://www.naranjax.com/"
  },
  {
    name: "Banco Galicia",
    deepLink: "galicia://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=com.mosync.app_Banco_Galicia",
    fallbackURL: "https://www.galicia.ar/personas/app-galicia"
  },
  {
    name: "Santander Argentina",
    deepLink: "santanderrio://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=ar.com.santander.rio.mbanking",
    fallbackURL: "https://www.santander.com.ar/personas/canales-de-atencion/app-santander"
  },
  {
    name: "BBVA Argentina",
    deepLink: "bbva://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=com.bbva.nxt_argentina",
    fallbackURL: "https://www.bbva.com.ar/personas/servicios-digitales/app-bbva.html"
  },
  {
    name: "Banco Nación",
    deepLink: "bna://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=com.banconacion.bnamas",
    fallbackURL: "https://bna.com.ar/personas/bnamas"
  },
  {
    name: "Banco Provincia",
    deepLink: "cuentadni://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=ar.com.bancoprovincia.CuentaDNI",
    fallbackURL: "https://www.bancoprovincia.com.ar/cuentadni/"
  },
  {
    name: "Brubank",
    deepLink: "brubank://",
    androidStoreURL: "https://play.google.com/store/apps/details?id=com.brubank",
    fallbackURL: "https://www.brubank.com/descargar-app"
  }
];

const receiptMaxBytes = 10 * 1024 * 1024;
const receiptTypes = new Set(["image/jpeg", "image/png", "image/webp"]);
const receiptExtensionPattern = /\.(jpe?g|png|webp)$/i;

async function validateReceiptImage(file: File) {
  if (!receiptExtensionPattern.test(file.name) || !receiptTypes.has(file.type.toLowerCase())) {
    return "El formato no es válido. Usá una imagen JPG, JPEG, PNG o WEBP.";
  }

  if (file.size > receiptMaxBytes) {
    return "La imagen supera el tamaño máximo permitido de 10 MB.";
  }

  if (!(await hasReceiptImageSignature(file))) {
    return "El formato no es válido. Usá una imagen JPG, JPEG, PNG o WEBP.";
  }

  return "";
}

async function hasReceiptImageSignature(file: File) {
  const bytes = new Uint8Array(await file.slice(0, 12).arrayBuffer());
  const isJpeg = bytes[0] === 0xff && bytes[1] === 0xd8 && bytes[2] === 0xff;
  const isPng =
    bytes[0] === 0x89 &&
    bytes[1] === 0x50 &&
    bytes[2] === 0x4e &&
    bytes[3] === 0x47 &&
    bytes[4] === 0x0d &&
    bytes[5] === 0x0a &&
    bytes[6] === 0x1a &&
    bytes[7] === 0x0a;
  const isWebP =
    bytes[0] === 0x52 &&
    bytes[1] === 0x49 &&
    bytes[2] === 0x46 &&
    bytes[3] === 0x46 &&
    bytes[8] === 0x57 &&
    bytes[9] === 0x45 &&
    bytes[10] === 0x42 &&
    bytes[11] === 0x50;
  return isJpeg || isPng || isWebP;
}

function receiptWhatsAppMessage(receiptURL: string) {
  return [
    "Hola, te envio el comprobante de pago.",
    receiptURL,
    "El link vence en 5 horas."
  ].join("\n");
}

function buildWhatsAppReceiptURL(phone: string, message: string) {
  const digits = phone.replace(/\D/g, "");
  if (digits.length < 6) return "";
  const text = message ? `?text=${encodeURIComponent(message)}` : "";
  return `https://wa.me/${digits}${text}`;
}

function receiptUploadErrorMessage(error: unknown) {
  const code = error instanceof Error ? error.message : "";
  switch (code) {
    case "invalid_upload":
      return "La imagen no paso la validacion del servidor. Proba con JPG, PNG o WebP menor a 10 MB.";
    case "object_store_unavailable":
      return "El almacenamiento de comprobantes no esta disponible. Intenta nuevamente en unos minutos.";
    case "presign_failed":
      return "No pudimos preparar la carga del comprobante. Intenta nuevamente.";
    case "upload_failed":
      return "No pudimos conectar con el almacenamiento de imagenes. Revisa la conexion o intenta nuevamente.";
    case "upload_not_found":
    case "complete_failed":
      return "No pudimos confirmar la carga del comprobante. Intenta nuevamente.";
    default:
      return "No pudimos subir el comprobante. Revisa la imagen o intenta nuevamente.";
  }
}

function formatDateTime(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "la fecha indicada";
  return new Intl.DateTimeFormat("es-AR", {
    dateStyle: "short",
    timeStyle: "short"
  }).format(date);
}

type CartItem = {
  id: string;
  name: string;
  price: number;
  quantity: number;
};

export function MenuPublicPage({ menu }: { menu: PublicMenu }) {
  const [cart, setCart] = useState<Record<string, CartItem>>({});
  const [openCategoryID, setOpenCategoryID] = useState<string | null>(null);
  const [checkoutOpen, setCheckoutOpen] = useState(false);
  const firstCategoryButtonRef = useRef<HTMLButtonElement | null>(null);
  const { mode, toggleMode } = useThemeMode();
  const total = useMemo(
    () => Object.values(cart).reduce((sum, item) => sum + item.price * item.quantity, 0),
    [cart]
  );
  const cartCount = useMemo(
    () => Object.values(cart).reduce((sum, item) => sum + item.quantity, 0),
    [cart]
  );
  const productCount = useMemo(
    () => menu.category_sections.reduce((sum, section) => sum + section.items.length, 0),
    [menu.category_sections]
  );
  const promoText = useMemo(() => {
    const promo = menu.items.find((item) => item.promo_label)?.promo_label;
    return promo ? `Promo activa: ${promo}` : "Pedido directo por WhatsApp";
  }, [menu.items]);

  function addItem(item: { id: string; name: string; price_cents: number }) {
    setCart((current) => ({
      ...current,
      [item.id]: {
        id: item.id,
        name: item.name,
        price: item.price_cents,
        quantity: (current[item.id]?.quantity || 0) + 1
      }
    }));
  }

  function removeItem(id: string) {
    setCart((current) => {
      const next = { ...current };
      if (!next[id]) return next;
      next[id] = { ...next[id], quantity: next[id].quantity - 1 };
      if (next[id].quantity <= 0) delete next[id];
      return next;
    });
  }

  function deleteItem(id: string) {
    setCart((current) => {
      const next = { ...current };
      delete next[id];
      return next;
    });
  }

  function openCheckout() {
    if (cartCount) {
      setCheckoutOpen(true);
      return;
    }
    const firstCategory = menu.category_sections[0]?.category;
    if (firstCategory) {
      setOpenCategoryID(categoryKey(firstCategory));
      window.setTimeout(() => firstCategoryButtonRef.current?.focus(), 0);
    }
  }

  function sendOrder(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!Object.keys(cart).length) return;
    const form = new FormData(event.currentTarget);
    const lines = Object.values(cart).map((item) => `${item.quantity} x ${item.name} - ${money(item.price * item.quantity)}`);
    const paymentMethod = String(form.get("payment_method") || "Efectivo");
    const message = [
      "Hola, quiero hacer este pedido:",
      ...lines,
      `Total: ${money(total)}`,
      "",
      "Datos de entrega:",
      `Nombre: ${String(form.get("customer_name") || "").trim()}`,
      `Direccion: ${String(form.get("customer_address") || "").trim()}`,
      `Entre calles: ${String(form.get("between_streets") || "").trim()}`,
      `Referencia: ${String(form.get("address_reference") || "").trim() || "-"}`,
      "",
      `Pago: ${paymentMethod}`,
      menu.store.payment_alias ? `Alias de transferencia: ${menu.store.payment_alias}` : ""
    ].filter(Boolean);
    window.location.href = `https://wa.me/${menu.store.whatsapp_phone}?text=${encodeURIComponent(message.join("\n"))}`;
  }

  useEffect(() => {
    if (!checkoutOpen) return;
    function closeOnEscape(event: KeyboardEvent) {
      if (event.key === "Escape") setCheckoutOpen(false);
    }
    document.addEventListener("keydown", closeOnEscape);
    return () => document.removeEventListener("keydown", closeOnEscape);
  }, [checkoutOpen]);

  return (
    <main className={cn(productThemeClass("menu", mode), "menu-shop-shell")}>
      <header className="menu-shop-header">
        <div className="mx-auto flex max-w-3xl items-center justify-between gap-3 overflow-hidden px-3 py-3">
          <div className="flex min-w-0 items-center gap-3">
            <span className="menu-shop-logo" aria-hidden="true">{storeInitials(menu.store.name)}</span>
            <h1 className="min-w-0 truncate font-display text-2xl font-bold leading-none sm:text-3xl">{menu.store.name}</h1>
          </div>
          <div className="shrink-0">
            <ThemeToggle mode={mode} onToggle={toggleMode} />
          </div>
        </div>
      </header>

      <div className="menu-promo-strip">{promoText}</div>

      <section className="mx-auto max-w-3xl px-3 py-5">
        <div className="menu-hero-card mb-5">
          <div className="menu-hero-frame">
            {menu.store.cover_image_url ? (
              <img className="menu-hero-image" src={menu.store.cover_image_url} alt={`Imagen de ${menu.store.name}`} decoding="async" />
            ) : null}
            <div className="menu-hero-copy">
              <span className="menu-stamp w-fit">Menu al toque</span>
              <p className="mt-4 max-w-sm font-display text-6xl font-bold leading-none">Hace tu pedido rapido</p>
            </div>
          </div>
        </div>

        <div className="menu-ticket mb-6 overflow-hidden">
          <div className="flex items-center justify-between gap-3 border-b-2 border-border bg-secondary px-4 py-3 text-secondary-foreground">
            <h2 className="font-display text-4xl font-bold leading-none">Categorias</h2>
            <span className="hidden text-xs font-bold uppercase sm:inline">{productCount} productos</span>
          </div>
          {menu.category_sections.length ? (
            <div aria-label="Categorias del menu">
              {menu.category_sections.map((section, index) => {
                const preview = section.items.find((item) => item.image_url);
                const key = categoryKey(section.category);
                const expanded = openCategoryID === key;
                return (
                  <section key={key} className="border-b border-border last:border-b-0">
                    <button
                      ref={index === 0 ? firstCategoryButtonRef : undefined}
                      type="button"
                      className="menu-category-row w-full text-left"
                      aria-expanded={expanded}
                      aria-controls={`cat-panel-${key}`}
                      onClick={() => setOpenCategoryID(expanded ? null : key)}
                    >
                      <span className="flex min-w-0 items-center gap-3">
                        <span className="menu-category-thumb" aria-hidden="true">
                          {preview?.image_url ? (
                            <img className="h-full w-full object-cover" src={preview.image_url} alt="" loading="lazy" decoding="async" />
                          ) : (
                            section.category.name.slice(0, 2)
                          )}
                        </span>
                        <span className="min-w-0">
                          <span className="block truncate text-base font-bold uppercase">{section.category.name}</span>
                          <span className="block text-xs font-semibold text-muted-foreground">{section.items.length} opciones</span>
                        </span>
                      </span>
                      <span className="flex items-center gap-2">
                        <span className="menu-stamp">{expanded ? "Cerrar" : "Ver"}</span>
                        <ChevronDown className={cn("h-5 w-5 transition-transform duration-150", expanded && "rotate-180")} aria-hidden="true" />
                      </span>
                    </button>
                    {expanded ? (
                      <div id={`cat-panel-${key}`}>
                        {section.items.length ? (
                          section.items.map((item) => (
                            <article key={item.id} className="menu-product-card">
                              <div className="flex gap-3">
                                {item.image_url ? (
                                  <img className="menu-product-thumb" src={item.image_url} alt={`Imagen de ${item.name}`} loading="lazy" decoding="async" />
                                ) : (
                                  <div className="menu-product-placeholder" aria-hidden="true">{item.name.slice(0, 2)}</div>
                                )}
                                <div className="min-w-0 flex-1">
                                  <div className="flex flex-wrap items-center gap-2">
                                    <h3 className="font-display text-3xl font-bold leading-none">{item.name}</h3>
                                    {item.promo_label ? <span className="menu-stamp">{item.promo_label}</span> : null}
                                  </div>
                                  {item.description ? <p className="mt-1 line-clamp-3 text-sm leading-5 text-muted-foreground">{item.description}</p> : null}
                                  <div className="mt-3 flex items-center justify-between gap-3">
                                    <strong className="font-display text-4xl font-bold leading-none text-primary">{money(item.price_cents)}</strong>
                                    <Button size="icon" className="shrink-0" onClick={() => addItem(item)} aria-label={`Agregar ${item.name}`}>
                                      <Plus className="h-4 w-4" aria-hidden="true" />
                                      <span className="sr-only">Agregar</span>
                                    </Button>
                                  </div>
                                </div>
                              </div>
                            </article>
                          ))
                        ) : (
                          <p className="px-4 py-4 text-sm text-muted-foreground">Esta categoria todavia no tiene productos.</p>
                        )}
                      </div>
                    ) : null}
                  </section>
                );
              })}
            </div>
          ) : (
            <div className="p-4">
              <EmptyState title="Todavia no hay categorias cargadas." />
            </div>
          )}
        </div>

        {!menu.category_sections.length ? <EmptyState title="Todavia no hay productos cargados." /> : null}
      </section>

      <div className="menu-bottom-order">
        <button className="menu-bottom-order-inner" type="button" onClick={openCheckout} aria-label={cartCount ? "Abrir pedido" : "Elegir productos"}>
          <ShoppingCart className="h-5 w-5" aria-hidden="true" />
          <span className="font-bold">{cartCount ? `Ver pedido (${cartCount})` : "Elegir categoria"}</span>
          <span className="menu-total-pill">{money(total)}</span>
        </button>
      </div>

      {checkoutOpen ? (
        <div className="menu-checkout-backdrop" role="presentation" onMouseDown={() => setCheckoutOpen(false)}>
          <section
            className="menu-checkout-modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="checkout-title"
            onMouseDown={(event) => event.stopPropagation()}
          >
            <Card className="menu-ticket max-h-[88dvh] overflow-y-auto">
              <CardContent className="p-5">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <h2 id="checkout-title" className="font-display text-5xl font-bold leading-none">Tu pedido</h2>
                    <p className="mt-1 text-sm text-muted-foreground">Revisa el carrito y completa los datos para WhatsApp.</p>
                  </div>
                  <Button variant="ghost" size="icon" onClick={() => setCheckoutOpen(false)} aria-label="Cerrar pedido">
                    <X className="h-4 w-4" aria-hidden="true" />
                  </Button>
                </div>

                <div className="mt-4 space-y-3">
                  {Object.values(cart).length ? (
                    Object.values(cart).map((item) => (
                      <div key={item.id} className="menu-cart-row">
                        <div className="min-w-0">
                          <p className="truncate text-sm font-semibold">{item.quantity} x {item.name}</p>
                          <p className="font-mono text-xs text-muted-foreground">{money(item.price * item.quantity)}</p>
                        </div>
                        <div className="flex shrink-0 items-center gap-1">
                          <Button variant="ghost" size="icon" onClick={() => removeItem(item.id)} aria-label={`Quitar uno de ${item.name}`}>
                            <Minus className="h-4 w-4" aria-hidden="true" />
                          </Button>
                          <Button variant="ghost" size="icon" onClick={() => addItem({ id: item.id, name: item.name, price_cents: item.price })} aria-label={`Agregar uno de ${item.name}`}>
                            <Plus className="h-4 w-4" aria-hidden="true" />
                          </Button>
                          <Button variant="destructive" size="icon" onClick={() => deleteItem(item.id)} aria-label={`Eliminar ${item.name} del carrito`}>
                            <Trash2 className="h-4 w-4" aria-hidden="true" />
                          </Button>
                        </div>
                      </div>
                    ))
                  ) : (
                    <p className="rounded-md bg-muted p-4 text-sm text-muted-foreground">Todavia no agregaste productos.</p>
                  )}
                </div>

                <div className="mt-5 grid gap-1 border-t-2 border-border pt-4 sm:flex sm:items-center sm:justify-between">
                  <span className="text-sm text-muted-foreground">Total</span>
                  <strong className="font-display text-5xl leading-none text-primary sm:text-6xl">{money(total)}</strong>
                </div>
                <form id="menu-order-form" className="mt-5 space-y-4" onSubmit={sendOrder}>
                  <div className="space-y-2">
                    <Label htmlFor="customer_name">
                      Nombre <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                    </Label>
                    <Input id="customer_name" name="customer_name" required placeholder="Tu nombre" />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="customer_address">
                      Direccion <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                    </Label>
                    <Input id="customer_address" name="customer_address" required placeholder="Calle y numero" />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="between_streets">
                      Entre calles <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                    </Label>
                    <Input id="between_streets" name="between_streets" required placeholder="Entre A y B" />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="address_reference">Referencia</Label>
                    <Textarea id="address_reference" name="address_reference" placeholder="Depto, color de puerta, local" />
                  </div>
                  <fieldset className="space-y-2">
                    <legend className="text-sm font-medium text-muted-foreground">Forma de pago</legend>
                    <div className="grid grid-cols-2 gap-2">
                      {["Efectivo", "Transferencia"].map((method) => (
                        <label key={method} className="flex min-h-11 cursor-pointer items-center gap-2 rounded-md border-2 border-border p-3 text-sm font-semibold transition-colors hover:border-primary">
                          <input name="payment_method" type="radio" value={method} defaultChecked={method === "Efectivo"} />
                          {method}
                        </label>
                      ))}
                    </div>
                  </fieldset>
                  {menu.store.payment_alias ? <p className="rounded-md bg-muted p-3 text-sm text-muted-foreground">Alias {menu.store.payment_alias}</p> : null}
                  <Button className="w-full" disabled={!cartCount}>
                    <Send className="h-4 w-4" aria-hidden="true" />
                    Enviar por WhatsApp
                  </Button>
                </form>
              </CardContent>
            </Card>
          </section>
        </div>
      ) : null}
    </main>
  );
}

function categoryKey(category: { id?: string; name: string }) {
  return category.id || category.name.toLowerCase().replace(/\s+/g, "-");
}

function storeInitials(name: string) {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase())
    .join("") || "M";
}
