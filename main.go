package main

import (
    "fmt"
    "mpt"
)

func main() {
    // Criar nova árvore
    trie := mpt.NewTrie()
    
    fmt.Println("=== Inserções ===")
    
    // Inserir alguns pares chave-valor
    testData := map[string]string{
        "dog":    "poodle",
        "doge":   "shiba",
        "dogecoin": "cryptocurrency",
        "cat":    "siamese",
        "catnip": "herb",
        "car":    "vehicle",
    }
    
    for key, value := range testData {
        err := trie.Insert([]byte(key), []byte(value))
        if err != nil {
            fmt.Printf("Erro ao inserir %s: %v\n", key, err)
        } else {
            fmt.Printf("✓ Inserido: %s -> %s\n", key, value)
        }
    }
    
    fmt.Printf("\nTamanho da árvore: %d\n", trie.Size())
    fmt.Printf("Root Hash: %x\n", trie.RootHash())
    
    fmt.Println("\n=== Buscas ===")
    
    // Buscar valores
    searchKeys := []string{"dog", "doge", "cat", "bird", "dogecoin"}
    for _, key := range searchKeys {
        value, err := trie.Get([]byte(key))
        if err != nil {
            fmt.Printf("Erro ao buscar %s: %v\n", key, err)
        } else if value == nil {
            fmt.Printf("✗ Chave não encontrada: %s\n", key)
        } else {
            fmt.Printf("✓ Encontrado: %s -> %s\n", key, string(value))
        }
    }
    
    fmt.Println("\n=== Remoções ===")
    
    // Remover algumas chaves
    removeKeys := []string{"doge", "catnip"}
    for _, key := range removeKeys {
        err := trie.Delete([]byte(key))
        if err != nil {
            fmt.Printf("Erro ao remover %s: %v\n", key, err)
        } else {
            fmt.Printf("✓ Removido: %s\n", key)
        }
    }
    
    fmt.Printf("\nNovo tamanho: %d\n", trie.Size())
    
    fmt.Println("\n=== Verificando remoções ===")
    for _, key := range removeKeys {
        exists, _ := trie.Has([]byte(key))
        if exists {
            fmt.Printf("✗ %s ainda existe!\n", key)
        } else {
            fmt.Printf("✓ %s corretamente removido\n", key)
        }
    }
    
    fmt.Println("\n=== Atualizações ===")
    
    // Atualizar valores
    err := trie.Insert([]byte("dog"), []byte("golden_retriever"))
    if err != nil {
        fmt.Printf("Erro: %v\n", err)
    } else {
        fmt.Printf("✓ Atualizado: dog -> golden_retriever\n")
    }
    
    value, _ := trie.Get([]byte("dog"))
    fmt.Printf("Novo valor de dog: %s\n", string(value))
    
    fmt.Println("\n=== Estrutura da Árvore ===")
    trie.PrintTree()
    
    fmt.Println("\n=== Hashes Merkle ===")
    trie.UpdateHash()
    fmt.Printf("Root Hash final: %x\n", trie.RootHash())
    
    // Demonstrando prova de Merkle (simplificada)
    fmt.Println("\n=== Propriedades da MPT ===")
    fmt.Printf("1. Determinística: mesma sequência de inserções produz mesmo hash\n")
    fmt.Printf("2. Persistente: modificações criam novos nós (immutable)\n")
    fmt.Printf("3. Verificável: qualquer mudança altera o root hash\n")
}