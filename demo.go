package main

// Demo determinística (referência 2026-12-16): loja com pedidos/clientes.
const SchemaDemo = `type Query {
  pedidos(first: Int): [Pedido!]!
  pedido(id: ID!): Pedido
  clientes(first: Int): [Cliente!]!
}
type Pedido {
  id: ID!
  total: Float!
  status: String!
  cliente: Cliente!
  itens: [Item!]!
}
type Cliente {
  id: ID!
  nome: String!
  email: String
  pedidos(first: Int): [Pedido!]!
}
type Item {
  sku: String!
  quantidade: Int!
  preco: Float!
}
`

const QueryDemo = `query Painel {
  pedidos(first: 20) {
    id
    total
    status
    cliente { nome email }
    itens { sku quantidade }
  }
  destaque: pedido(id: "101") { id total }
}
`

func RelatorioDemo() Relatorio { return Analisar(SchemaDemo, QueryDemo) }
