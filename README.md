# Sistema de Chamados Internos

Aplicacao web para registrar e acompanhar chamados internos. O backend foi escrito em Go com API REST e PostgreSQL. O frontend usa React, TypeScript, Vite, React Router, TanStack Query, React Hook Form e Zod.

## Funcionalidades

- CRUD de chamados via API.
- Listagem com filtros por status, prioridade, responsavel e busca textual.
- Tela de criação, edicao e detalhe de chamados.
- Cards de resumo com totais da base.
- Atribuição manual ou automatica de responsavel.
- Seed inicial com 3 responsaveis ativos.
- Cadastro de novos responsaveis para atribuicao de chamados.

## Requisitos

- Docker e Docker Compose.
- Go instalado.
- Node.js e npm instalados.

## Rodar tudo de uma vez

Na raiz do projeto:

```bash
npm run dev
```

Esse comando:

- sobe o PostgreSQL com Docker Compose;
- cria `backend/.env` e `frontend/.env` se ainda nao existirem;
- instala dependencias do frontend se `node_modules` nao existir;
- inicia o backend em `http://localhost:8080`;
- inicia o frontend em `http://127.0.0.1:5173/`.

Para parar backend e frontend, pressione `Ctrl+C` no terminal. O container PostgreSQL continua rodando em segundo plano; para parar tambem o banco, rode:

```bash
docker compose down
```

## Banco de dados

Suba o PostgreSQL local:

```bash
docker compose up -d
```

O banco usa as credenciais definidas em `docker-compose.yml`:

```text
host: localhost
port: 5433
database: vaga_project
user: vaga_user
password: vaga_password
```

As migrations ficam em `backend/migrations` e sao aplicadas automaticamente quando o backend inicia.

## Backend

Copie o exemplo de ambiente se necessario:

```bash
cp backend/.env.example backend/.env
```

Rode os testes:

```bash
cd backend
GOCACHE=/tmp/go-cache go test ./...
```

Inicie a API:

```bash
go run ./cmd/api
```

A API sobe em `http://localhost:8080`.

Variaveis do backend:

- `APP_PORT`: porta HTTP da API. Padrao: `8080`.
- `DATABASE_URL`: URL de conexao PostgreSQL.
- `MIGRATIONS_DIR`: diretorio das migrations. Padrao: `migrations`.

Se `DATABASE_URL` nao estiver definido, o backend usa um repositorio em memoria. Esse modo e util apenas para desenvolvimento rapido e testes locais sem banco.

Endpoints principais:

- `GET /ping`
- `GET /api/responsibles`
- `POST /api/responsibles`
- `GET /api/tickets`
- `GET /api/tickets/stats`
- `GET /api/tickets/:id`
- `POST /api/tickets`
- `PUT /api/tickets/:id`
- `DELETE /api/tickets/:id`

## Frontend

Copie o exemplo de ambiente se necessario:

```bash
cp frontend/.env.example frontend/.env
```

Instale dependencias e inicie o Vite:

```bash
cd frontend
npm install
npm run dev
```

O frontend usa:

```env
VITE_API_URL=http://localhost:8080
```

Para validar build de producao:

```bash
npm run build
```

## Decisoes tecnicas

Para a distribuição automatica, chamad.
Comentarios em chamadosos em aberto sao os chamados com status `open` ou `in_progress`. Chamados `resolved` e `closed` nao entram na contagem.

Quando ha empate na quantidade de chamados em aberto, o backend escolhe o responsavel ativo com menor `id`.

O sistema inicia com tres responsaveis ativos por seed e tambem permite cadastrar novos responsaveis pela tela `Responsaveis`.

## Arquitetura, SOLID e DRY

O backend foi organizado em camadas simples:

- `handlers`: recebem HTTP, validam parametros de rota/query/body e traduzem erros para status HTTP.
- `services`: concentram regras de negocio, como validacao de entrada e distribuicao automatica.
- `repositories`: isolam persistencia, com implementacao PostgreSQL e implementacao em memoria para testes.
- `models`: definem os contratos principais da aplicacao.

Essa separacao evita colocar regra de negocio nos handlers e permite testar o service sem depender de HTTP ou banco. O service depende de uma interface de repositorio, o que aplica inversao de dependencia e facilita trocar PostgreSQL por memoria nos testes.

Para reduzir duplicacao, filtros, parse de ids e tratamento de erros ficam em helpers internos dos handlers. A regra de atribuicao automatica existe em um unico ponto no service, entao criacao e edicao seguem o mesmo criterio.

## Testes

Os testes automatizados cobrem:

- regra de distribuicao automatica;
- desconsiderar chamados `resolved` e `closed` na contagem de abertos;
- validacao de responsavel manual obrigatorio;
- cadastro de responsaveis e uso na distribuicao;
- endpoints HTTP principais de chamados e responsaveis;
- filtros e estatisticas no repositorio em memoria.

Para rodar:

```bash
cd backend
GOCACHE=/tmp/go-cache go test ./...
```

## CSS e interface

O desafio permite uma interface organizada e funcional sem exigir design profissional. Optei por CSS proprio em `frontend/src/styles.css` para manter o projeto pequeno, sem adicionar uma dependencia visual pesada apenas para este escopo.

Mesmo sem framework CSS, a interface segue um conjunto consistente de componentes: botoes, badges, paineis, tabela, formulario, modal e grid responsivo. Essa escolha reduz dependencias e deixa o avaliador ver diretamente a organizacao visual implementada.

## Evolucoes futuras

- Autenticacao e permissoes por perfil.
- Historico de alteracoes.
- Comentarios em chamados.
- Upload de anexos.
- Testes de integracao com PostgreSQL.
