import type React from "react";
import { useEffect, useMemo, useState } from "react";
import QRCode from "qrcode";
import { Copy, Download, ExternalLink, Link2, Phone, Plus, Printer, QrCode, RefreshCw, Save, Trash2, Upload, X } from "lucide-react";
import { apiRequest, authHeaders } from "../lib/api";
import { absoluteURL, copyTextToClipboard, formatBytes } from "../lib/utils";
import { Actor, Alias, ProcessedImage, QRPage, Receipt } from "../lib/types";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";
import { Textarea } from "../components/ui/textarea";
import { DashboardShell, EmptyState, FormMessage, LoadingState, PageHeader } from "../components/AppChrome";

type Message = { text: string; tone: "error" | "success" | "muted" };

export function QRAliasDashboard() {
  const token = localStorage.getItem("qralias:token") || "";
  const [actor, setActor] = useState<Actor | null>(null);
  const [pages, setPages] = useState<QRPage[]>([]);
  const [selectedPageID, setSelectedPageID] = useState("");
  const [loading, setLoading] = useState(true);
  const [busyAction, setBusyAction] = useState("");
  const [message, setMessage] = useState<Message>({ text: "", tone: "muted" });
  const [qrPage, setQRPage] = useState<QRPage | null>(null);
  const [qrMessage, setQRMessage] = useState<Message>({ text: "", tone: "muted" });
  const [receipts, setReceipts] = useState<Receipt[]>([]);
  const [receiptMessage, setReceiptMessage] = useState<Message>({ text: "", tone: "muted" });

  const selectedPage = useMemo(
    () => pages.find((page) => page.id === selectedPageID) || pages[0] || null,
    [pages, selectedPageID]
  );

  function logout() {
    localStorage.removeItem("qralias:token");
    window.location.assign("/qralias/login");
  }

  async function load() {
    if (!token) {
      window.location.assign(`/qralias/login?next=${encodeURIComponent(window.location.pathname)}`);
      return;
    }
    setLoading(true);
    try {
      const me = await apiRequest<Actor>("/qralias/api/user/me", token);
      const data = await apiRequest<{ pages: QRPage[] }>("/qralias/api/user/pages", token);
      const receiptData = await apiRequest<{ receipts: Receipt[] }>("/qralias/api/user/receipts", token);
      setActor(me);
      setPages(data.pages || []);
      setReceipts(receiptData.receipts || []);
      setSelectedPageID((current) => current || data.pages?.[0]?.id || "");
    } catch {
      logout();
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void load();
  }, []);

  async function createPage(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    setMessage({ text: "", tone: "muted" });
    setBusyAction("create-page");
    try {
      const page = await apiRequest<QRPage>("/qralias/api/user/pages", token, {
        method: "POST",
        body: JSON.stringify({
          title: String(data.get("title") || "").trim(),
          description: String(data.get("description") || "").trim(),
          whatsapp_phone: String(data.get("whatsapp_phone") || "").trim()
        })
      });
      setPages((current) => [page, ...current]);
      setSelectedPageID(page.id);
      form.reset();
      setMessage({ text: "Pagina creada.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos crear la pagina.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function updateSelectedPage(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedPage) {
      setMessage({ text: "Primero crea una pagina.", tone: "error" });
      return;
    }
    const data = new FormData(event.currentTarget);
    setMessage({ text: "", tone: "muted" });
    setBusyAction("update-page");
    try {
      const updatedPage = await apiRequest<QRPage>(`/qralias/api/user/pages/${selectedPage.id}`, token, {
        method: "PUT",
        body: JSON.stringify({
          title: String(data.get("title") || "").trim(),
          description: String(data.get("description") || "").trim(),
          whatsapp_phone: String(data.get("whatsapp_phone") || "").trim()
        })
      });
      replacePage(updatedPage);
      setSelectedPageID(updatedPage.id);
      setMessage({ text: "Pagina actualizada.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos actualizar la pagina. Revisa titulo y WhatsApp.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function addAlias(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedPage) {
      setMessage({ text: "Primero crea una pagina.", tone: "error" });
      return;
    }
    const form = event.currentTarget;
    const data = new FormData(form);
    setMessage({ text: "", tone: "muted" });
    setBusyAction("add-alias");
    try {
      await apiRequest<Alias>(`/qralias/api/user/pages/${selectedPage.id}/aliases`, token, {
        method: "POST",
        body: JSON.stringify({
          label: String(data.get("label") || "").trim(),
          copy_value: String(data.get("copy_value") || "").trim(),
          deep_link_url: String(data.get("deep_link_url") || "").trim(),
          sort_order: Number(data.get("sort_order") || 0)
        })
      });
      form.reset();
      setMessage({ text: "Alias agregado. Abrir la pagina publica para verlo.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos agregar el alias.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  function replacePage(updatedPage: QRPage) {
    setPages((current) => current.map((page) => (page.id === updatedPage.id ? updatedPage : page)));
    setQRPage((current) => (current?.id === updatedPage.id ? updatedPage : current));
  }

  async function uploadProcessedLogo(processed: ProcessedImage) {
    if (!window.ImageUploadPipeline) {
      throw new Error("image_pipeline_missing");
    }
    return window.ImageUploadPipeline.uploadProcessedImage(processed, {
      authHeaders: authHeaders(token),
      presignEndpoint: "/qralias/api/user/uploads/images",
      uploadEndpoint: (uploadID) => `/qralias/api/user/uploads/images/${uploadID}/object`,
      completeEndpoint: (uploadID) => `/qralias/api/user/uploads/images/${uploadID}/complete`
    });
  }

  async function updatePageLogo(page: QRPage, logoUploadID: string) {
    const updatedPage = await apiRequest<QRPage>(`/qralias/api/user/pages/${page.id}/logo`, token, {
      method: "PUT",
      body: JSON.stringify({ logo_upload_id: logoUploadID })
    });
    replacePage(updatedPage);
    return updatedPage;
  }

  async function handleLogoFile(file: File) {
    if (!qrPage) return;
    if (!window.ImageUploadPipeline) {
      setQRMessage({ text: "No esta disponible el optimizador de imagenes.", tone: "error" });
      return;
    }
    setBusyAction("qr-logo");
    setQRMessage({ text: "", tone: "muted" });
    try {
      const processed = await window.ImageUploadPipeline.processImageFile(file);
      const upload = await uploadProcessedLogo(processed);
      await updatePageLogo(qrPage, upload.id);
      setQRMessage({ text: "Logo cargado para este QR.", tone: "success" });
    } catch {
      setQRMessage({ text: "No pudimos cargar el logo. Usa JPG, PNG o WebP menor a 15 MB.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function removeLogo() {
    if (!qrPage) return;
    setBusyAction("qr-logo");
    setQRMessage({ text: "", tone: "muted" });
    try {
      await updatePageLogo(qrPage, "");
      setQRMessage({ text: "Logo quitado del QR.", tone: "success" });
    } catch {
      setQRMessage({ text: "No pudimos quitar el logo.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function copyPageLink(href: string) {
    const didCopy = await copyTextToClipboard(absoluteURL(href));
    setMessage(
      didCopy
        ? { text: "Link copiado.", tone: "success" }
        : { text: "No pudimos copiar el link automaticamente.", tone: "error" }
    );
  }

  async function copyReceiptLink(receipt: Receipt) {
    const didCopy = await copyTextToClipboard(absoluteURL(receipt.public_url));
    setReceiptMessage(
      didCopy
        ? { text: "Link de comprobante copiado.", tone: "success" }
        : { text: "No pudimos copiar el link automaticamente.", tone: "error" }
    );
  }

  async function deleteReceipt(receiptID: string) {
    if (!window.confirm("Eliminar este comprobante? Se borrara de MinIO.")) return;
    setBusyAction(`delete-receipt-${receiptID}`);
    setReceiptMessage({ text: "", tone: "muted" });
    try {
      await apiRequest<Receipt>(`/qralias/api/user/receipts/${receiptID}`, token, { method: "DELETE" });
      setReceipts((current) => current.filter((receipt) => receipt.id !== receiptID));
      setReceiptMessage({ text: "Comprobante eliminado.", tone: "success" });
    } catch {
      setReceiptMessage({ text: "No pudimos eliminar el comprobante.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  return (
    <DashboardShell user={actor?.email} onLogout={logout} theme="qralias">
      <PageHeader
        eyebrow="QR Alias"
        title="Centro de cobros"
        description="Paginas publicas con alias copiables, enlaces de pago y una lectura clara para usuarios mobile."
        action={
          <Button variant="outline" onClick={() => void load()}>
            <RefreshCw className="h-4 w-4" aria-hidden="true" />
            Actualizar
          </Button>
        }
      />

      <div className="mt-8 grid gap-6 xl:grid-cols-[380px_1fr]">
        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Nueva pagina</CardTitle>
              <CardDescription>La URL publica queda estable para imprimirla en un QR.</CardDescription>
            </CardHeader>
            <CardContent>
              <form className="space-y-4" onSubmit={createPage}>
                <div className="space-y-2">
                  <Label htmlFor="title">
                    Titulo <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                  </Label>
                  <Input id="title" name="title" required placeholder="Mis alias" />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="description">Descripcion</Label>
                  <Textarea id="description" name="description" placeholder="Formas de pago" />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="whatsapp_phone">WhatsApp comprobantes</Label>
                  <Input id="whatsapp_phone" name="whatsapp_phone" inputMode="tel" placeholder="+5491132120111" />
                </div>
                <Button className="w-full" disabled={busyAction === "create-page"} aria-busy={busyAction === "create-page"}>
                  <Plus className="h-4 w-4" aria-hidden="true" />
                  {busyAction === "create-page" ? "Creando..." : "Crear pagina"}
                </Button>
              </form>
            </CardContent>
          </Card>

          {selectedPage ? (
            <Card>
              <CardHeader>
                <CardTitle>Editar pagina</CardTitle>
                <CardDescription>Cambia nombre, descripcion y WhatsApp de comprobantes sin cambiar el QR.</CardDescription>
              </CardHeader>
              <CardContent>
                <form key={selectedPage.id} className="space-y-4" onSubmit={updateSelectedPage}>
                  <div className="space-y-2">
                    <Label htmlFor="edit_page_id">Pagina</Label>
                    <select
                      id="edit_page_id"
                      className="flex h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
                      value={selectedPage.id}
                      onChange={(event) => setSelectedPageID(event.target.value)}
                    >
                      {pages.map((page) => (
                        <option key={page.id} value={page.id}>{page.title}</option>
                      ))}
                    </select>
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="edit_title">
                      Titulo <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                    </Label>
                    <Input id="edit_title" name="title" required defaultValue={selectedPage.title} />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="edit_description">Descripcion</Label>
                    <Textarea id="edit_description" name="description" defaultValue={selectedPage.description} />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="edit_whatsapp_phone">WhatsApp comprobantes</Label>
                    <Input
                      id="edit_whatsapp_phone"
                      name="whatsapp_phone"
                      inputMode="tel"
                      defaultValue={selectedPage.whatsapp_phone || ""}
                      placeholder="+5491132120111"
                    />
                  </div>
                  <Button className="w-full" disabled={busyAction === "update-page"} aria-busy={busyAction === "update-page"}>
                    <Save className="h-4 w-4" aria-hidden="true" />
                    {busyAction === "update-page" ? "Guardando..." : "Guardar cambios"}
                  </Button>
                </form>
              </CardContent>
            </Card>
          ) : null}

          <Card>
            <CardHeader>
              <CardTitle>Nuevo alias</CardTitle>
              <CardDescription>Se agrega a la pagina seleccionada.</CardDescription>
            </CardHeader>
            <CardContent>
              <form className="space-y-4" onSubmit={addAlias}>
                <div className="space-y-2">
                  <Label htmlFor="page_id">Pagina</Label>
                  <select
                    id="page_id"
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 text-sm"
                    value={selectedPage?.id || ""}
                    onChange={(event) => setSelectedPageID(event.target.value)}
                  >
                    {pages.map((page) => (
                      <option key={page.id} value={page.id}>{page.title}</option>
                    ))}
                  </select>
                </div>
                <div className="space-y-2">
                  <Label htmlFor="label">
                    Etiqueta <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                  </Label>
                  <Input id="label" name="label" required placeholder="Mercado Pago" />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="copy_value">
                    Valor a copiar <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                  </Label>
                  <Input id="copy_value" name="copy_value" required placeholder="mi.alias.mp" />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="deep_link_url">Link banco/billetera</Label>
                  <Input id="deep_link_url" name="deep_link_url" type="url" placeholder="https://..." />
                </div>
                <input type="hidden" name="sort_order" value="0" />
                <Button className="w-full" disabled={!selectedPage || busyAction === "add-alias"} aria-busy={busyAction === "add-alias"}>
                  <Plus className="h-4 w-4" aria-hidden="true" />
                  {busyAction === "add-alias" ? "Agregando..." : "Agregar alias"}
                </Button>
              </form>
            </CardContent>
          </Card>
          <FormMessage message={message.text} tone={message.tone} />
        </div>

        <div className="space-y-8">
          <section aria-labelledby="pages-title">
            <div className="mb-4 flex items-center justify-between gap-3">
              <h2 id="pages-title" className="font-display text-2xl font-semibold">Paginas</h2>
              <Badge variant="outline">{pages.length} activas</Badge>
            </div>
            {loading ? (
              <LoadingState label="Cargando paginas" />
            ) : pages.length ? (
              <div className="space-y-3">
                {pages.map((page) => {
                  const href = `/qralias/${page.public_id}`;
                  return (
                    <article key={page.id} className="surface-panel p-5">
                      <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center">
                        <div>
                          <div className="flex items-center gap-2">
                            <QrCode className="h-4 w-4 text-primary" aria-hidden="true" />
                            <h3 className="font-display text-xl font-semibold">{page.title}</h3>
                            <Badge variant={page.active ? "default" : "outline"}>{page.active ? "Activa" : "Inactiva"}</Badge>
                          </div>
                          <p className="mt-2 text-sm text-muted-foreground">{page.description || "Sin descripcion"}</p>
                          <p className="mt-1 flex items-center gap-1 text-sm text-muted-foreground">
                            <Phone className="h-3.5 w-3.5" aria-hidden="true" />
                            {page.whatsapp_phone ? `Comprobantes ${page.whatsapp_phone}` : "Sin WhatsApp de comprobantes"}
                          </p>
                          <p className="mt-3 break-all font-mono text-xs text-muted-foreground">{absoluteURL(href)}</p>
                        </div>
                        <div className="flex flex-wrap gap-2">
                          <Button variant="outline" size="sm" onClick={() => {
                            setQRPage(page);
                            setQRMessage({ text: "", tone: "muted" });
                          }}>
                            <QrCode className="h-4 w-4" aria-hidden="true" />
                            Ver QR
                          </Button>
                          <Button asChild variant="outline" size="sm">
                            <a href={href} target="_blank" rel="noreferrer">
                              <ExternalLink className="h-4 w-4" aria-hidden="true" />
                              Abrir
                            </a>
                          </Button>
                          <Button variant="ghost" size="sm" onClick={() => void copyPageLink(href)}>
                            <Copy className="h-4 w-4" aria-hidden="true" />
                            Copiar
                          </Button>
                        </div>
                      </div>
                    </article>
                  );
                })}
              </div>
            ) : (
              <EmptyState
                title="Todavia no creaste paginas."
                description="Crea una pagina para empezar a agregar alias y compartir un QR estable."
                action={<Link2 className="mx-auto h-5 w-5 text-primary" aria-hidden="true" />}
              />
            )}
          </section>

          <section aria-labelledby="receipts-title">
            <div className="mb-4 flex items-center justify-between gap-3">
              <div>
                <h2 id="receipts-title" className="font-display text-2xl font-semibold">Comprobantes</h2>
                <p className="mt-1 text-sm text-muted-foreground">Links temporales recibidos por WhatsApp. Se eliminan a las 5 horas.</p>
              </div>
              <Badge variant="outline">{receipts.length} activos</Badge>
            </div>
            {receipts.length ? (
              <div className="space-y-3">
                {receipts.map((receipt) => (
                  <article key={receipt.id} className="surface-panel p-5">
                    <div className="flex flex-col gap-4 md:flex-row md:items-center">
                      <img
                        src={receipt.image_url}
                        alt=""
                        className="h-24 w-full rounded-md object-cover md:w-28"
                        loading="lazy"
                        decoding="async"
                      />
                      <div className="min-w-0 flex-1">
                        <h3 className="font-display text-lg font-semibold">{receipt.page_title}</h3>
                        <p className="mt-1 text-sm text-muted-foreground">
                          {receipt.original_name} · {formatBytes(receipt.size_bytes)} · vence {formatDateTime(receipt.expires_at)}
                        </p>
                        <a className="mt-2 block break-all font-mono text-xs text-primary" href={receipt.public_url} target="_blank" rel="noreferrer">
                          {absoluteURL(receipt.public_url)}
                        </a>
                      </div>
                      <div className="flex flex-wrap gap-2">
                        <Button asChild variant="outline" size="sm">
                          <a href={receipt.download_url}>
                            <Download className="h-4 w-4" aria-hidden="true" />
                            Descargar
                          </a>
                        </Button>
                        <Button variant="ghost" size="sm" onClick={() => void copyReceiptLink(receipt)}>
                          <Copy className="h-4 w-4" aria-hidden="true" />
                          Copiar
                        </Button>
                        <Button
                          variant="destructive"
                          size="sm"
                          disabled={busyAction === `delete-receipt-${receipt.id}`}
                          onClick={() => void deleteReceipt(receipt.id)}
                        >
                          <Trash2 className="h-4 w-4" aria-hidden="true" />
                          Eliminar
                        </Button>
                      </div>
                    </div>
                  </article>
                ))}
              </div>
            ) : (
              <EmptyState
                title="Todavia no hay comprobantes."
                description="Cuando alguien suba uno desde una pagina publica va a aparecer aca."
              />
            )}
            <FormMessage message={receiptMessage.text} tone={receiptMessage.tone} />
          </section>
        </div>
      </div>
      {qrPage ? (
        <QRCodeModal
          page={qrPage}
          publicURL={absoluteURL(`/qralias/${qrPage.public_id}`)}
          busy={busyAction === "qr-logo"}
          message={qrMessage}
          onClose={() => setQRPage(null)}
          onLogoFile={(file) => void handleLogoFile(file)}
          onRemoveLogo={() => void removeLogo()}
        />
      ) : null}
    </DashboardShell>
  );
}

function QRCodeModal({
  page,
  publicURL,
  busy,
  message,
  onClose,
  onLogoFile,
  onRemoveLogo
}: {
  page: QRPage;
  publicURL: string;
  busy: boolean;
  message: Message;
  onClose: () => void;
  onLogoFile: (file: File) => void;
  onRemoveLogo: () => void;
}) {
  const [qrDataURL, setQRDataURL] = useState("");

  useEffect(() => {
    let cancelled = false;
    QRCode.toDataURL(publicURL, {
      width: 420,
      margin: 1,
      errorCorrectionLevel: "M",
      color: {
        dark: "#111827",
        light: "#ffffff"
      }
    })
      .then((dataURL) => {
        if (!cancelled) setQRDataURL(dataURL);
      })
      .catch(() => {
        if (!cancelled) setQRDataURL("");
      });
    return () => {
      cancelled = true;
    };
  }, [publicURL]);

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") onClose();
    }
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [onClose]);

  return (
    <div className="qr-modal-backdrop" role="presentation" onMouseDown={onClose}>
      <section
        className="qr-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="qr-modal-title"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <div className="mb-4 flex items-start justify-between gap-3">
          <div>
            <h2 id="qr-modal-title" className="font-display text-2xl font-semibold">QR de la pagina</h2>
            <p className="mt-1 break-all text-sm text-muted-foreground">{publicURL}</p>
          </div>
          <Button variant="ghost" size="icon" onClick={onClose} aria-label="Cerrar QR">
            <X className="h-4 w-4" aria-hidden="true" />
          </Button>
        </div>

        <div className="qr-print-root">
          <div className="qr-print-card">
            {page.logo_url ? (
              <img className="qr-logo" src={page.logo_url} alt={`Logo de ${page.title}`} />
            ) : (
              <div className="qr-logo-placeholder">Logo</div>
            )}
            <h3 className="qr-print-title">{page.title}</h3>
            <div className="qr-code-frame">
              {qrDataURL ? (
                <img src={qrDataURL} alt={`QR para abrir ${page.title}`} />
              ) : (
                <div className="skeleton-line h-64 w-64" role="status" aria-label="Generando QR" />
              )}
            </div>
            <p className="qr-print-url">{publicURL}</p>
            <p className="qr-powered">Powered by sebarray.tech</p>
          </div>
        </div>

        <div className="mt-5 grid gap-3 sm:grid-cols-2">
          <label className="inline-flex min-h-11 cursor-pointer items-center justify-center gap-2 rounded-md border border-border px-4 py-2 text-sm font-semibold transition-colors hover:bg-muted focus-within:ring-2 focus-within:ring-ring">
            <Upload className="h-4 w-4" aria-hidden="true" />
            {busy ? "Cargando..." : "Cargar logo"}
            <input
              className="sr-only"
              type="file"
              accept="image/jpeg,image/png,image/webp"
              disabled={busy}
              onChange={(event) => {
                const file = event.target.files?.[0];
                if (file) onLogoFile(file);
                event.target.value = "";
              }}
            />
          </label>
          <Button type="button" onClick={() => window.print()} disabled={!qrDataURL}>
            <Printer className="h-4 w-4" aria-hidden="true" />
            Imprimir QR
          </Button>
        </div>
        <div className="mt-3 flex items-center justify-between gap-3">
          <FormMessage message={message.text} tone={message.tone} />
          {page.logo_url ? (
            <Button type="button" variant="ghost" size="sm" onClick={onRemoveLogo} disabled={busy}>
              Quitar logo
            </Button>
          ) : null}
        </div>
      </section>
    </div>
  );
}

function formatDateTime(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "fecha invalida";
  return new Intl.DateTimeFormat("es-AR", {
    dateStyle: "short",
    timeStyle: "short"
  }).format(date);
}
