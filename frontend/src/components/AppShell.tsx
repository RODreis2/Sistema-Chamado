import { ClipboardList } from "lucide-react";
import type { ReactNode } from "react";
import { Link } from "react-router-dom";

type AppShellProps = {
  children: ReactNode;
};

export function AppShell({ children }: AppShellProps) {
  return (
    <div className="app-shell">
      <header className="app-header">
        <div className="brand">
          <span className="brand-icon" aria-hidden="true">
            <ClipboardList size={22} />
          </span>
          <div>
            <h1>Chamados Internos</h1>
            <p>Atendimento, prioridade e distribuicao de demandas</p>
          </div>
          <nav className="app-nav" aria-label="Navegacao principal">
            <Link to="/">Chamados</Link>
            <Link to="/responsibles">Responsaveis</Link>
          </nav>
        </div>
      </header>
      <main className="app-main">{children}</main>
    </div>
  );
}
