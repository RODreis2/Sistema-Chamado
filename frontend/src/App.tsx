import { Navigate, Route, Routes } from "react-router-dom";
import { AppShell } from "./components/AppShell";
import { ResponsibleListPage } from "./pages/ResponsibleListPage";
import { TicketDetailPage } from "./pages/TicketDetailPage";
import { TicketFormPage } from "./pages/TicketFormPage";
import { TicketListPage } from "./pages/TicketListPage";

export function App() {
  return (
    <AppShell>
      <Routes>
        <Route path="/" element={<TicketListPage />} />
        <Route path="/responsibles" element={<ResponsibleListPage />} />
        <Route path="/tickets/:id" element={<TicketDetailPage />} />
        <Route path="/tickets/new" element={<TicketFormPage mode="create" />} />
        <Route path="/tickets/:id/edit" element={<TicketFormPage mode="edit" />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </AppShell>
  );
}
