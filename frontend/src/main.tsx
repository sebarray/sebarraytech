import { createRoot } from "react-dom/client";
import { AuthPage, EmployeeLoginPage } from "./pages/AuthPage";
import { KurokawaLanding, PortfolioPage, ProductLanding, NotFoundPage } from "./pages/MarketingPages";
import { MenuDashboard } from "./pages/MenuDashboard";
import { MenuPublicPage, QRAliasPublicPage, QRAliasReceiptPage } from "./pages/PublicPages";
import { QRAliasDashboard } from "./pages/QRAliasDashboard";
import type { AppPayload, AuthProps, PublicMenu, PublicQRPage, Receipt } from "./lib/types";
import "./styles.css";

function readPayload(): AppPayload {
  const node = document.getElementById("app-data");
  if (!node?.textContent) {
    return { Page: "not-found", Title: "Sebarray Tech", Props: {} };
  }

  try {
    return JSON.parse(node.textContent) as AppPayload;
  } catch {
    return { Page: "not-found", Title: "Sebarray Tech", Props: {} };
  }
}

function App() {
  const payload = readPayload();

  switch (payload.Page) {
    case "portfolio":
      return <PortfolioPage />;
    case "qralias-landing":
      return <ProductLanding product="qralias" />;
    case "menu-landing":
      return <ProductLanding product="menu" />;
    case "kurokawa-landing":
      return <KurokawaLanding />;
    case "auth":
      return <AuthPage props={payload.Props as AuthProps} />;
    case "menu-employee-login":
      return <EmployeeLoginPage />;
    case "qralias-dashboard":
      return <QRAliasDashboard />;
    case "menu-dashboard":
      return <MenuDashboard />;
    case "qralias-public":
      return <QRAliasPublicPage page={payload.Props as PublicQRPage} />;
    case "qralias-receipt":
      return <QRAliasReceiptPage receipt={payload.Props as Receipt} />;
    case "menu-public":
      return <MenuPublicPage menu={payload.Props as PublicMenu} />;
    default:
      return <NotFoundPage />;
  }
}

createRoot(document.getElementById("root") as HTMLElement).render(<App />);
