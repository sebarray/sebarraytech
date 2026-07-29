export type AppPayload<T = unknown> = {
  Page: string;
  Title: string;
  Props: T;
};

export type AuthProps = {
  Product: "qralias" | "menu";
  ProductName: string;
  Title: string;
  Description: string;
  LoginEndpoint: string;
  RegisterEndpoint: string;
  StorageKey: string;
  HomePath: string;
  LandingPath: string;
};

export type Actor = {
  kind: "owner" | "employee";
  id: string;
  owner_user_id: string;
  email?: string;
  username?: string;
  permissions: string[];
};

export type QRPage = {
  id: string;
  public_id: string;
  title: string;
  description: string;
  whatsapp_phone: string;
  logo_upload_id?: string;
  logo_url?: string;
  active: boolean;
};

export type Alias = {
  id: string;
  page_id: string;
  label: string;
  copy_value: string;
  deep_link_url: string;
  sort_order: number;
};

export type PublicQRPage = {
  page: QRPage;
  aliases: Alias[];
};

export type Receipt = {
  id: string;
  page_id: string;
  page_public_id: string;
  page_title: string;
  user_id: string;
  upload_id: string;
  bucket: string;
  object_key: string;
  content_type: string;
  size_bytes: number;
  width: number;
  height: number;
  original_name: string;
  public_url: string;
  image_url: string;
  download_url: string;
  created_at: string;
  expires_at: string;
  deleted_at?: string;
};

export type PresignedUpload = {
  upload: {
    id: string;
  };
  upload_url: string;
  expires_at: string;
};

export type Store = {
  id: string;
  public_id: string;
  name: string;
  whatsapp_phone: string;
  payment_alias: string;
  cover_image_upload_id?: string;
  cover_image_url?: string;
  theme_preset: string;
  accent_color: string;
  active: boolean;
};

export type Category = {
  id: string;
  store_id: string;
  name: string;
  sort_order: number;
};

export type MenuItem = {
  id: string;
  store_id: string;
  category_id?: string;
  category_name?: string;
  name: string;
  description: string;
  price_cents: number;
  promo_label?: string;
  image_upload_id?: string;
  image_url?: string;
  active: boolean;
  sort_order: number;
};

export type Employee = {
  id: string;
  username: string;
  active: boolean;
};

export type PublicMenu = {
  store: Store;
  categories: Category[];
  items: MenuItem[];
  category_sections: Array<{
    category: Category;
    items: MenuItem[];
  }>;
};

export type ProcessedImage = {
  blob: Blob;
  previewUrl: string;
  originalName: string;
  originalSize: number;
  sourceContentType: string;
  contentType: string;
  width: number;
  height: number;
  size: number;
};

declare global {
  interface Window {
    ImageUploadPipeline?: {
      formatBytes(bytes: number): string;
      processImageFile(file: File): Promise<ProcessedImage>;
      uploadProcessedImage<T = { id: string }>(
        processed: ProcessedImage,
        options: {
          authHeaders?: Record<string, string>;
          presignEndpoint: string;
          uploadEndpoint?: (uploadID: string) => string;
          completeEndpoint: (uploadID: string) => string;
        }
      ): Promise<T>;
    };
  }
}
