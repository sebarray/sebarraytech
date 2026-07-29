import type React from "react";
import { useEffect, useMemo, useState } from "react";
import { ExternalLink, ImagePlus, Plus, RefreshCw, Trash2 } from "lucide-react";
import { apiRequest, authHeaders } from "../lib/api";
import { absoluteURL, centsToPrice, money, priceToCents } from "../lib/utils";
import { Actor, Category, Employee, MenuItem, ProcessedImage, Store } from "../lib/types";
import { DashboardShell, EmptyState, FormMessage, LoadingState, PageHeader } from "../components/AppChrome";
import { Badge } from "../components/ui/badge";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "../components/ui/card";
import { Input } from "../components/ui/input";
import { Label } from "../components/ui/label";
import { NativeSelect } from "../components/ui/native-select";
import { Textarea } from "../components/ui/textarea";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "../components/ui/tabs";

type Message = { text: string; tone: "error" | "success" | "muted" };
type ItemDraft = {
  id: string;
  name: string;
  description: string;
  price: string;
  categoryName: string;
  promoLabel: string;
  sortOrder: string;
  active: boolean;
  imageUploadID: string;
};

const emptyDraft: ItemDraft = {
  id: "",
  name: "",
  description: "",
  price: "",
  categoryName: "",
  promoLabel: "",
  sortOrder: "0",
  active: true,
  imageUploadID: ""
};

export function MenuDashboard() {
  const token = localStorage.getItem("menu:token") || "";
  const [actor, setActor] = useState<Actor | null>(null);
  const [stores, setStores] = useState<Store[]>([]);
  const [selectedStoreID, setSelectedStoreID] = useState("");
  const [items, setItems] = useState<MenuItem[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [loading, setLoading] = useState(true);
  const [busyAction, setBusyAction] = useState("");
  const [message, setMessage] = useState<Message>({ text: "", tone: "muted" });
  const [draft, setDraft] = useState<ItemDraft>(emptyDraft);
  const [pendingImage, setPendingImage] = useState<ProcessedImage | null>(null);
  const [pendingCover, setPendingCover] = useState<ProcessedImage | null>(null);

  const selectedStore = useMemo(
    () => stores.find((store) => store.id === selectedStoreID) || stores[0] || null,
    [stores, selectedStoreID]
  );
  const isOwner = actor?.kind === "owner";

  function logout() {
    localStorage.removeItem("menu:token");
    window.location.assign("/menu/login");
  }

  async function loadStores() {
    const data = await apiRequest<{ stores: Store[] }>("/menu/api/user/stores", token);
    setStores(data.stores || []);
    setSelectedStoreID((current) => current || data.stores?.[0]?.id || "");
    return data.stores || [];
  }

  async function loadStoreData(storeID: string) {
    if (!storeID) {
      setItems([]);
      setCategories([]);
      return;
    }
    const [itemData, categoryData] = await Promise.all([
      apiRequest<{ items: MenuItem[] }>(`/menu/api/user/items?store_id=${encodeURIComponent(storeID)}`, token),
      apiRequest<{ categories: Category[] }>(`/menu/api/user/categories?store_id=${encodeURIComponent(storeID)}`, token)
    ]);
    setItems(itemData.items || []);
    setCategories(categoryData.categories || []);
  }

  async function loadEmployees() {
    if (!isOwner) return;
    const data = await apiRequest<{ employees: Employee[] }>("/menu/api/user/employees", token);
    setEmployees(data.employees || []);
  }

  async function load() {
    if (!token) {
      window.location.assign(`/menu/login?next=${encodeURIComponent(window.location.pathname)}`);
      return;
    }
    setLoading(true);
    try {
      const me = await apiRequest<Actor>("/menu/api/me", token);
      setActor(me);
      const nextStores = await loadStores();
      const storeID = selectedStoreID || nextStores[0]?.id || "";
      await loadStoreData(storeID);
      if (me.kind === "owner") {
        const data = await apiRequest<{ employees: Employee[] }>("/menu/api/user/employees", token);
        setEmployees(data.employees || []);
      }
    } catch {
      logout();
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void load();
  }, []);

  useEffect(() => {
    if (selectedStoreID) {
      void loadStoreData(selectedStoreID);
      setDraft(emptyDraft);
      setPendingImage(null);
      setPendingCover(null);
    }
  }, [selectedStoreID]);

  function categoryByName(name: string) {
    const normalized = name.trim().toLowerCase();
    return categories.find((category) => category.name.trim().toLowerCase() === normalized) || null;
  }

  async function resolveCategory(name: string) {
    const categoryName = name.trim();
    if (!categoryName) {
      throw new Error("category_required");
    }
    const existing = categoryByName(categoryName);
    if (existing) return existing;
    if (!isOwner || !selectedStore) {
      throw new Error("category_forbidden");
    }
    const category = await apiRequest<Category>("/menu/api/user/categories", token, {
      method: "POST",
      body: JSON.stringify({
        store_id: selectedStore.id,
        name: categoryName,
        sort_order: categories.length + 1
      })
    });
    setCategories((current) => (current.some((item) => item.id === category.id) ? current : [...current, category]));
    return category;
  }

  async function uploadProcessed(processed: ProcessedImage) {
    if (!window.ImageUploadPipeline) {
      throw new Error("image_pipeline_missing");
    }
    return window.ImageUploadPipeline.uploadProcessedImage(processed, {
      authHeaders: authHeaders(token),
      presignEndpoint: "/menu/api/user/uploads/images",
      uploadEndpoint: (uploadID) => `/menu/api/user/uploads/images/${uploadID}/object`,
      completeEndpoint: (uploadID) => `/menu/api/user/uploads/images/${uploadID}/complete`
    });
  }

  async function handleImageFile(file: File, target: "item" | "cover") {
    if (!window.ImageUploadPipeline) {
      setMessage({ text: "No esta disponible el optimizador de imagenes.", tone: "error" });
      return;
    }
    try {
      const processed = await window.ImageUploadPipeline.processImageFile(file);
      if (target === "item") setPendingImage(processed);
      if (target === "cover") setPendingCover(processed);
      setMessage({ text: "Imagen optimizada lista para subir.", tone: "success" });
    } catch {
      setMessage({ text: "La imagen debe ser JPG, PNG o WebP y pesar menos de 15 MB.", tone: "error" });
    }
  }

  async function createStore(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    setMessage({ text: "", tone: "muted" });
    setBusyAction("create-store");
    try {
      const store = await apiRequest<Store>("/menu/api/user/stores", token, {
        method: "POST",
        body: JSON.stringify({
          name: String(data.get("name") || "").trim(),
          whatsapp_phone: String(data.get("whatsapp_phone") || "").trim(),
          payment_alias: String(data.get("payment_alias") || "").trim()
        })
      });
      setStores((current) => [store, ...current]);
      setSelectedStoreID(store.id);
      form.reset();
      setMessage({ text: "Comercio creado.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos crear el comercio.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function deleteStore(storeID: string) {
    if (!window.confirm("Eliminar este comercio?")) return;
    try {
      setBusyAction("delete-store");
      await apiRequest(`/menu/api/user/stores/${storeID}`, token, { method: "DELETE" });
      const next = stores.filter((store) => store.id !== storeID);
      setStores(next);
      setSelectedStoreID(next[0]?.id || "");
      setMessage({ text: "Comercio eliminado.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos eliminar el comercio.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function saveItem(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedStore) return;
    const priceCents = priceToCents(draft.price);
    if (Number.isNaN(priceCents) || priceCents < 0) {
      setMessage({ text: "Revisa el precio.", tone: "error" });
      return;
    }
    setBusyAction("save-item");
    try {
      const category = await resolveCategory(draft.categoryName);
      let imageUploadID = draft.imageUploadID;
      if (pendingImage) {
        const upload = await uploadProcessed(pendingImage);
        imageUploadID = upload.id;
      }
      await apiRequest(draft.id ? `/menu/api/user/items/${draft.id}` : "/menu/api/user/items", token, {
        method: draft.id ? "PUT" : "POST",
        body: JSON.stringify({
          store_id: selectedStore.id,
          name: draft.name.trim(),
          description: draft.description.trim(),
          price_cents: priceCents,
          category_id: category.id,
          promo_label: draft.promoLabel.trim(),
          image_upload_id: imageUploadID,
          active: draft.active,
          sort_order: Number(draft.sortOrder || 0)
        })
      });
      setDraft(emptyDraft);
      setPendingImage(null);
      await loadStoreData(selectedStore.id);
      setMessage({ text: draft.id ? "Producto guardado." : "Producto agregado.", tone: "success" });
    } catch (error) {
      const text = error instanceof Error && error.message === "category_forbidden"
        ? "Esa categoria no existe. El duenio tiene que crearla."
        : "No pudimos guardar el producto.";
      setMessage({ text, tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function deleteItem(itemID: string) {
    if (!window.confirm("Eliminar este producto?")) return;
    try {
      setBusyAction("delete-item");
      await apiRequest(`/menu/api/user/items/${itemID}`, token, { method: "DELETE" });
      setItems((current) => current.filter((item) => item.id !== itemID));
      setMessage({ text: "Producto eliminado.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos eliminar el producto.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function createCategory(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedStore) return;
    const form = event.currentTarget;
    const data = new FormData(form);
    setBusyAction("create-category");
    try {
      const category = await apiRequest<Category>("/menu/api/user/categories", token, {
        method: "POST",
        body: JSON.stringify({
          store_id: selectedStore.id,
          name: String(data.get("name") || "").trim(),
          sort_order: Number(data.get("sort_order") || 0)
        })
      });
      setCategories((current) => (current.some((item) => item.id === category.id) ? current : [...current, category]));
      form.reset();
      setMessage({ text: "Categoria creada.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos crear la categoria.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function deleteCategory(categoryID: string) {
    if (!window.confirm("Eliminar esta categoria? Los productos quedaran pendientes.")) return;
    try {
      setBusyAction("delete-category");
      await apiRequest(`/menu/api/user/categories/${categoryID}`, token, { method: "DELETE" });
      setCategories((current) => current.filter((category) => category.id !== categoryID));
      await loadStoreData(selectedStoreID);
      setMessage({ text: "Categoria eliminada.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos eliminar la categoria.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function saveAppearance(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedStore) return;
    const form = event.currentTarget;
    const data = new FormData(form);
    setBusyAction("save-appearance");
    try {
      let coverImageUploadID = selectedStore.cover_image_upload_id || "";
      if (pendingCover) {
        const upload = await uploadProcessed(pendingCover);
        coverImageUploadID = upload.id;
      }
      const updated = await apiRequest<Store>(`/menu/api/user/stores/${selectedStore.id}/settings`, token, {
        method: "PUT",
        body: JSON.stringify({
          payment_alias: String(data.get("payment_alias") || "").trim(),
          cover_image_upload_id: coverImageUploadID,
          theme_preset: String(data.get("theme_preset") || "default"),
          accent_color: String(data.get("accent_color") || "green")
        })
      });
      setStores((current) => current.map((store) => (store.id === updated.id ? updated : store)));
      setPendingCover(null);
      setMessage({ text: "Apariencia guardada.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos guardar la apariencia.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  async function createEmployee(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    setBusyAction("create-employee");
    try {
      await apiRequest<Employee>("/menu/api/user/employees", token, {
        method: "POST",
        body: JSON.stringify({
          username: String(data.get("username") || "").trim(),
          password: String(data.get("password") || "")
        })
      });
      form.reset();
      await loadEmployees();
      setMessage({ text: "Empleado creado.", tone: "success" });
    } catch {
      setMessage({ text: "No pudimos crear el empleado.", tone: "error" });
    } finally {
      setBusyAction("");
    }
  }

  function editItem(item: MenuItem) {
    setDraft({
      id: item.id,
      name: item.name,
      description: item.description || "",
      price: centsToPrice(item.price_cents),
      categoryName: item.category_name || "",
      promoLabel: item.promo_label || "",
      sortOrder: String(item.sort_order || 0),
      active: item.active,
      imageUploadID: item.image_upload_id || ""
    });
    setPendingImage(null);
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  return (
    <DashboardShell user={actor?.email || actor?.username} onLogout={logout} theme="menu">
      <PageHeader
        eyebrow="Menu al toque"
        title="Mostrador digital"
        description="Administra locales, combos, categorias, promos, imagenes y empleados desde un panel pensado para comida rapida."
        action={
          <div className="flex gap-2">
            <NativeSelect value={selectedStoreID} onChange={(event) => setSelectedStoreID(event.target.value)} aria-label="Comercio seleccionado">
              {stores.map((store) => <option key={store.id} value={store.id}>{store.name}</option>)}
            </NativeSelect>
            <Button variant="outline" onClick={() => void load()}>
              <RefreshCw className="h-4 w-4" aria-hidden="true" />
              Actualizar
            </Button>
          </div>
        }
      />

      <FormMessage message={message.text} tone={message.tone} />

      {loading ? (
        <div className="mt-8">
          <LoadingState label="Cargando datos del comercio" />
        </div>
      ) : !stores.length && !isOwner ? (
        <EmptyState title="No hay comercios asignados." description="Pedile al duenio que cree un comercio para poder cargar productos." />
      ) : (
        <Tabs defaultValue={isOwner ? "stores" : "items"} className="mt-8 grid gap-6 lg:grid-cols-[220px_1fr]">
          <TabsList
            aria-label="Secciones del panel de menu"
            className="flex h-auto w-full justify-start gap-2 overflow-x-auto bg-transparent p-0 lg:sticky lg:top-24 lg:flex-col lg:items-stretch lg:self-start lg:overflow-visible"
          >
            {isOwner ? <MenuSectionTrigger value="stores">Comercios</MenuSectionTrigger> : null}
            <MenuSectionTrigger value="items">Productos</MenuSectionTrigger>
            {isOwner ? <MenuSectionTrigger value="categories">Categorias</MenuSectionTrigger> : null}
            {isOwner ? <MenuSectionTrigger value="appearance">Apariencia</MenuSectionTrigger> : null}
            {isOwner ? <MenuSectionTrigger value="employees">Empleados</MenuSectionTrigger> : null}
          </TabsList>

          <div className="min-w-0">
            {isOwner ? (
              <TabsContent value="stores" className="mt-0">
                <div className="grid gap-6 lg:grid-cols-[360px_1fr]">
                  <Card>
                    <CardHeader>
                      <CardTitle>Nuevo comercio</CardTitle>
                      <CardDescription>Nombre, WhatsApp y alias de transferencia.</CardDescription>
                    </CardHeader>
                    <CardContent>
                      <form className="space-y-4" onSubmit={createStore}>
                        <Field name="name" label="Nombre" placeholder="Cafe Norte" required />
                        <Field name="whatsapp_phone" label="WhatsApp" placeholder="+5491132120111" required />
                        <Field name="payment_alias" label="Alias transferencia" placeholder="cafe.norte.mp" />
                        <Button className="w-full" disabled={busyAction === "create-store"} aria-busy={busyAction === "create-store"}>
                          <Plus className="h-4 w-4" aria-hidden="true" />
                          {busyAction === "create-store" ? "Creando..." : "Crear comercio"}
                        </Button>
                      </form>
                    </CardContent>
                  </Card>
                  <StoreList stores={stores} onDelete={deleteStore} />
                </div>
              </TabsContent>
            ) : null}

          <TabsContent value="items" className="mt-0">
            <div className="grid gap-6 xl:grid-cols-[390px_1fr]">
              <Card>
                <CardHeader>
                  <CardTitle>{draft.id ? "Editar producto" : "Producto"}</CardTitle>
                  <CardDescription>Categoria existente o nueva, precio, promo e imagen.</CardDescription>
                </CardHeader>
                <CardContent>
                  <form className="space-y-4" onSubmit={saveItem}>
                    <Field label="Producto" value={draft.name} onChange={(value) => setDraft({ ...draft, name: value })} required placeholder="Cafe con leche" />
                    <Field label="Descripcion" value={draft.description} onChange={(value) => setDraft({ ...draft, description: value })} placeholder="Vaso grande" />
                    <Field label="Precio" value={draft.price} onChange={(value) => setDraft({ ...draft, price: value })} required placeholder="1200" inputMode="decimal" />
                    <div className="space-y-2">
                      <Label htmlFor="category_name">
                        Categoria <span className="text-destructive">*</span><span className="sr-only"> requerido</span>
                      </Label>
                      <Input
                        id="category_name"
                        list="category-options"
                        value={draft.categoryName}
                        onChange={(event) => setDraft({ ...draft, categoryName: event.target.value })}
                        required
                        placeholder="Cafeteria"
                      />
                      <datalist id="category-options">
                        {categories.map((category) => <option key={category.id} value={category.name} />)}
                      </datalist>
                      <p className="text-xs text-muted-foreground">
                        {isOwner ? "Si no existe, se crea al guardar." : "Elegir una categoria existente."}
                      </p>
                    </div>
                    <Field label="Tag promo/descuento" value={draft.promoLabel} onChange={(value) => setDraft({ ...draft, promoLabel: value })} placeholder="2x1, Promo, 15% OFF" />
                    <Field label="Orden" value={draft.sortOrder} onChange={(value) => setDraft({ ...draft, sortOrder: value })} inputMode="numeric" />
                    <label className="flex items-center gap-2 text-sm text-muted-foreground">
                      <input type="checkbox" checked={draft.active} onChange={(event) => setDraft({ ...draft, active: event.target.checked })} />
                      Activo
                    </label>
                    <ImagePicker
                      label="Imagen producto"
                      processed={pendingImage}
                      currentUrl={!pendingImage ? items.find((item) => item.id === draft.id)?.image_url : ""}
                      onFile={(file) => handleImageFile(file, "item")}
                      onClear={() => {
                        setPendingImage(null);
                        setDraft({ ...draft, imageUploadID: "" });
                      }}
                    />
                    <div className="grid gap-2">
                      <Button disabled={!selectedStore || busyAction === "save-item"} aria-busy={busyAction === "save-item"}>
                        {busyAction === "save-item" ? "Guardando..." : draft.id ? "Guardar cambios" : "Guardar producto"}
                      </Button>
                      {draft.id ? <Button type="button" variant="outline" onClick={() => setDraft(emptyDraft)}>Cancelar edicion</Button> : null}
                    </div>
                  </form>
                </CardContent>
              </Card>
              <ItemList items={items} onEdit={editItem} onDelete={deleteItem} />
            </div>
          </TabsContent>

          {isOwner ? (
            <TabsContent value="categories" className="mt-0">
              <div className="grid gap-6 lg:grid-cols-[360px_1fr]">
                <Card>
                  <CardHeader>
                    <CardTitle>Nueva categoria</CardTitle>
                    <CardDescription>Ordena como se agrupan los productos en el menu publico.</CardDescription>
                  </CardHeader>
                  <CardContent>
                    <form className="space-y-4" onSubmit={createCategory}>
                      <Field name="name" label="Nombre" placeholder="Promos" required />
                      <Field name="sort_order" label="Orden" placeholder="0" inputMode="numeric" />
                      <Button className="w-full" disabled={!selectedStore || busyAction === "create-category"} aria-busy={busyAction === "create-category"}>
                        {busyAction === "create-category" ? "Creando..." : "Crear categoria"}
                      </Button>
                    </form>
                  </CardContent>
                </Card>
                <CategoryList categories={categories} onDelete={deleteCategory} />
              </div>
            </TabsContent>
          ) : null}

          {isOwner ? (
            <TabsContent value="appearance" className="mt-0">
              <Card>
                <CardHeader>
                  <CardTitle>Apariencia publica</CardTitle>
                  <CardDescription>Portada, alias de transferencia y estilo visual del local.</CardDescription>
                </CardHeader>
                <CardContent>
                  <form className="grid gap-5 lg:grid-cols-2" onSubmit={saveAppearance}>
                    <div className="space-y-4">
                      <Field name="payment_alias" label="Alias transferencia" defaultValue={selectedStore?.payment_alias || ""} placeholder="cafe.norte.mp" />
                      <div className="grid gap-4 sm:grid-cols-2">
                        <div className="space-y-2">
                          <Label htmlFor="theme_preset">Estilo</Label>
                          <NativeSelect id="theme_preset" name="theme_preset" defaultValue={selectedStore?.theme_preset || "default"}>
                            <option value="default">Fast food</option>
                            <option value="compact">Compacto</option>
                            <option value="editorial">Promocional</option>
                          </NativeSelect>
                        </div>
                        <div className="space-y-2">
                          <Label htmlFor="accent_color">Color</Label>
                          <NativeSelect id="accent_color" name="accent_color" defaultValue={selectedStore?.accent_color || "green"}>
                            <option value="green">Verde</option>
                            <option value="gold">Dorado</option>
                            <option value="blue">Azul</option>
                            <option value="red">Rojo</option>
                          </NativeSelect>
                        </div>
                      </div>
                      <ImagePicker
                        label="Imagen superior"
                        processed={pendingCover}
                        currentUrl={!pendingCover ? selectedStore?.cover_image_url : ""}
                        onFile={(file) => handleImageFile(file, "cover")}
                        onClear={() => setPendingCover(null)}
                      />
                      <Button disabled={!selectedStore || busyAction === "save-appearance"} aria-busy={busyAction === "save-appearance"}>
                        {busyAction === "save-appearance" ? "Guardando..." : "Guardar apariencia"}
                      </Button>
                    </div>
                    <div className="rounded-lg border border-border bg-muted p-5">
                      <p className="text-sm font-bold uppercase text-muted-foreground">Preview mostrador</p>
                      <h3 className="mt-3 font-display text-5xl font-bold leading-none">{selectedStore?.name || "Tu local"}</h3>
                      <p className="mt-2 text-sm text-muted-foreground">Combo board, promos y ticket por WhatsApp.</p>
                      <div className="mt-5 rounded-md border-2 border-border bg-background p-4">
                        <div className="flex items-center justify-between">
                          <span>Combo doble</span>
                          <strong>{money(920000)}</strong>
                        </div>
                      </div>
                    </div>
                  </form>
                </CardContent>
              </Card>
            </TabsContent>
          ) : null}

          {isOwner ? (
            <TabsContent value="employees" className="mt-0">
              <div className="grid gap-6 lg:grid-cols-[360px_1fr]">
                <Card>
                  <CardHeader>
                    <CardTitle>Nuevo empleado</CardTitle>
                    <CardDescription>Usuario y password, sin email.</CardDescription>
                  </CardHeader>
                  <CardContent>
                    <form className="space-y-4" onSubmit={createEmployee}>
                      <Field name="username" label="Usuario" placeholder="caja_noche" required />
                      <Field name="password" label="Password" type="password" placeholder="********" required minLength={8} />
                      <Button className="w-full" disabled={busyAction === "create-employee"} aria-busy={busyAction === "create-employee"}>
                        {busyAction === "create-employee" ? "Creando..." : "Crear empleado"}
                      </Button>
                    </form>
                  </CardContent>
                </Card>
                <EmployeeList employees={employees} />
              </div>
            </TabsContent>
          ) : null}
          </div>
        </Tabs>
      )}
    </DashboardShell>
  );
}

function MenuSectionTrigger({ value, children }: { value: string; children: React.ReactNode }) {
  return (
    <TabsTrigger
      value={value}
      className="min-w-fit justify-start border border-border bg-card px-4 text-muted-foreground data-[state=active]:border-primary data-[state=active]:bg-primary data-[state=active]:text-primary-foreground lg:w-full"
    >
      {children}
    </TabsTrigger>
  );
}

function Field({
  label,
  value,
  onChange,
  id,
  name,
  ...props
}: {
  label: string;
  value?: string;
  onChange?: (value: string) => void;
} & Omit<React.InputHTMLAttributes<HTMLInputElement>, "onChange" | "value">) {
  const fieldID = id || name || label.toLowerCase().replace(/\s+/g, "-");
  const required = Boolean(props.required);
  return (
    <div className="space-y-2">
      <Label htmlFor={fieldID}>
        {label}
        {required ? (
          <>
            <span className="ml-1 text-destructive">*</span>
            <span className="sr-only"> requerido</span>
          </>
        ) : null}
      </Label>
      <Input
        id={fieldID}
        name={name}
        {...props}
        value={value}
        onChange={onChange ? (event) => onChange(event.target.value) : undefined}
      />
    </div>
  );
}

function ImagePicker({
  label,
  processed,
  currentUrl,
  onFile,
  onClear
}: {
  label: string;
  processed: ProcessedImage | null;
  currentUrl?: string;
  onFile: (file: File) => void;
  onClear: () => void;
}) {
  const meta = processed && window.ImageUploadPipeline
    ? `Original ${window.ImageUploadPipeline.formatBytes(processed.originalSize)} / Final ${window.ImageUploadPipeline.formatBytes(processed.size)} - ${processed.width}x${processed.height}px`
    : "";
  const src = processed?.previewUrl || currentUrl || "";
  return (
    <div className="space-y-2">
      <Label>{label}</Label>
      <label className="flex cursor-pointer items-center justify-between gap-3 rounded-md border border-dashed border-border p-4 text-sm text-muted-foreground transition-colors hover:bg-muted">
        <span className="flex items-center gap-2">
          <ImagePlus className="h-4 w-4" aria-hidden="true" />
          JPG, PNG o WebP hasta 15 MB
        </span>
        <input className="sr-only" type="file" accept="image/jpeg,image/png,image/webp" onChange={(event) => {
          const file = event.target.files?.[0];
          if (file) onFile(file);
          event.target.value = "";
        }} />
      </label>
      {src ? (
        <div className="rounded-md border border-border p-3">
          <img src={src} alt="" className="h-36 w-full rounded-md object-cover" />
          <p className="mt-2 text-xs text-muted-foreground">{meta || "Imagen actual."}</p>
          <Button type="button" variant="ghost" size="sm" className="mt-2" onClick={onClear}>Quitar imagen</Button>
        </div>
      ) : null}
    </div>
  );
}

function StoreList({ stores, onDelete }: { stores: Store[]; onDelete: (storeID: string) => void }) {
  if (!stores.length) {
    return <EmptyState title="Todavia no creaste comercios." description="Crea uno para empezar a cargar productos." />;
  }
  return (
    <div className="space-y-3">
      {stores.map((store) => (
        <article key={store.id} className="surface-panel p-5">
          <div className="flex flex-col justify-between gap-4 md:flex-row md:items-center">
            <div>
              <h3 className="font-display text-xl font-semibold">{store.name}</h3>
              <p className="mt-1 text-sm text-muted-foreground">WhatsApp {store.whatsapp_phone}</p>
              <p className="text-sm text-muted-foreground">{store.payment_alias ? `Alias ${store.payment_alias}` : "Sin alias de transferencia"}</p>
              <a className="mt-3 inline-flex items-center gap-1 break-all text-sm font-semibold text-primary" href={`/menu/${store.public_id}`} target="_blank" rel="noreferrer">
                {absoluteURL(`/menu/${store.public_id}`)}
                <ExternalLink className="h-3.5 w-3.5" aria-hidden="true" />
              </a>
            </div>
            <div className="flex items-center gap-2">
              <Badge variant={store.active ? "default" : "outline"}>{store.active ? "Activo" : "Inactivo"}</Badge>
              <Button variant="destructive" size="sm" onClick={() => onDelete(store.id)}>
                <Trash2 className="h-4 w-4" aria-hidden="true" />
                Eliminar
              </Button>
            </div>
          </div>
        </article>
      ))}
    </div>
  );
}

function ItemList({ items, onEdit, onDelete }: { items: MenuItem[]; onEdit: (item: MenuItem) => void; onDelete: (itemID: string) => void }) {
  if (!items.length) {
    return <EmptyState title="Todavia no hay productos." description="Agrega el primer producto con categoria, precio e imagen opcional." />;
  }
  return (
    <div className="space-y-3">
      {items.map((item) => (
        <article key={item.id} className="surface-panel p-4">
          <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
            {item.image_url ? <img src={item.image_url} alt={`Imagen de ${item.name}`} className="h-24 w-full rounded-md object-cover sm:w-28" loading="lazy" decoding="async" /> : null}
            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-2">
                <h3 className="font-display text-lg font-semibold">{item.name}</h3>
                {item.promo_label ? <Badge>{item.promo_label}</Badge> : null}
                <Badge variant="outline">{item.active ? "Activo" : "Inactivo"}</Badge>
              </div>
              <p className="mt-1 text-sm text-muted-foreground">
                {item.category_name || "Categoria pendiente"} · Orden {item.sort_order} · {item.description || "Sin descripcion"}
              </p>
              <strong className="mt-2 block font-mono text-sm">{money(item.price_cents)}</strong>
            </div>
            <div className="flex gap-2">
              <Button variant="outline" size="sm" onClick={() => onEdit(item)}>Editar</Button>
              <Button variant="ghost" size="sm" onClick={() => onDelete(item.id)}>Eliminar</Button>
            </div>
          </div>
        </article>
      ))}
    </div>
  );
}

function CategoryList({ categories, onDelete }: { categories: Category[]; onDelete: (categoryID: string) => void }) {
  if (!categories.length) {
    return <EmptyState title="Todavia no hay categorias." description="Las categorias ordenan el menu publico y el formulario de productos." />;
  }
  return (
    <div className="space-y-3">
      {categories.map((category) => (
        <article key={category.id} className="quiet-row rounded-lg border border-border bg-card px-5">
          <div>
            <h3 className="font-display text-lg font-semibold">{category.name}</h3>
            <p className="text-sm text-muted-foreground">Orden {category.sort_order}</p>
          </div>
          <Button variant="ghost" size="sm" onClick={() => onDelete(category.id)}>Eliminar</Button>
        </article>
      ))}
    </div>
  );
}

function EmployeeList({ employees }: { employees: Employee[] }) {
  if (!employees.length) {
    return <EmptyState title="Todavia no creaste empleados." description="Los empleados solo operan productos." />;
  }
  return (
    <div className="space-y-3">
      {employees.map((employee) => (
        <article key={employee.id} className="quiet-row rounded-lg border border-border bg-card px-5">
          <div>
            <h3 className="font-display text-lg font-semibold">{employee.username}</h3>
            <p className="text-sm text-muted-foreground">Puede agregar, editar y eliminar productos.</p>
          </div>
          <Badge variant={employee.active ? "default" : "outline"}>{employee.active ? "Activo" : "Inactivo"}</Badge>
        </article>
      ))}
    </div>
  );
}
