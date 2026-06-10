import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { ArrowLeft, Plus, UserRound } from "lucide-react";
import { z } from "zod";
import { Field } from "../components/Field";
import { createResponsible, listResponsibles } from "../services/api";
import { formatDate } from "../utils/labels";

const responsibleSchema = z.object({
  name: z.string().trim().min(2, "Informe um nome com pelo menos 2 caracteres")
});

type ResponsibleFormValues = z.infer<typeof responsibleSchema>;

export function ResponsibleListPage() {
  const queryClient = useQueryClient();

  const responsiblesQuery = useQuery({
    queryKey: ["responsibles"],
    queryFn: listResponsibles
  });

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors }
  } = useForm<ResponsibleFormValues>({
    resolver: zodResolver(responsibleSchema),
    defaultValues: { name: "" }
  });

  const mutation = useMutation({
    mutationFn: createResponsible,
    onSuccess: async () => {
      reset();
      await queryClient.invalidateQueries({ queryKey: ["responsibles"] });
    }
  });

  function onSubmit(values: ResponsibleFormValues) {
    mutation.mutate({ name: values.name.trim() });
  }

  return (
    <section className="page-stack">
      <div className="page-title-row">
        <div>
          <h2>Responsaveis</h2>
          <p>Cadastre pessoas que podem receber chamados por atribuicao manual ou automatica.</p>
        </div>
        <Link className="button button-ghost" to="/">
          <ArrowLeft size={18} />
          Voltar
        </Link>
      </div>

      <form className="form-panel compact-form" onSubmit={handleSubmit(onSubmit)}>
        {mutation.isError ? <div className="error-state">{mutation.error.message}</div> : null}
        <Field label="Nome do responsavel" error={errors.name?.message}>
          <input {...register("name")} placeholder="Ex: Mariana Costa" />
        </Field>
        <button className="button button-primary" type="submit" disabled={mutation.isPending}>
          <Plus size={18} />
          {mutation.isPending ? "Cadastrando..." : "Cadastrar responsavel"}
        </button>
      </form>

      <div className="table-panel">
        {responsiblesQuery.isLoading ? <div className="empty-state">Carregando responsaveis...</div> : null}
        {responsiblesQuery.isError ? <div className="error-state">{responsiblesQuery.error.message}</div> : null}
        {!responsiblesQuery.isLoading && !responsiblesQuery.isError && (responsiblesQuery.data?.length ?? 0) === 0 ? (
          <div className="empty-state">Nenhum responsavel cadastrado.</div>
        ) : null}

        {!responsiblesQuery.isLoading && !responsiblesQuery.isError && (responsiblesQuery.data?.length ?? 0) > 0 ? (
          <div className="responsible-list">
            {responsiblesQuery.data?.map((responsible) => (
              <div className="responsible-row" key={responsible.id}>
                <span className="responsible-avatar" aria-hidden="true">
                  <UserRound size={18} />
                </span>
                <div>
                  <strong>{responsible.name}</strong>
                  <span>Cadastrado em {formatDate(responsible.created_at)}</span>
                </div>
              </div>
            ))}
          </div>
        ) : null}
      </div>
    </section>
  );
}
