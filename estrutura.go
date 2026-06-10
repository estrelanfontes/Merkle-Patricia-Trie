package mpt

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "strings"
)

// Nibble representa 4 bits (0-15)
type Nibble byte

// Node representa a interface para todos os tipos de nós
type Node interface {
    Hash() []byte
    String() string
    isDirty() bool
    setHash(hash []byte)
}

// BaseNode contém campos comuns a todos os nós
type BaseNode struct {
    hash  []byte // Cached hash
    dirty bool   // Precisa recomputar hash?
}

func (b *BaseNode) Hash() []byte {
    return b.hash
}

func (b *BaseNode) isDirty() bool {
    return b.dirty
}

func (b *BaseNode) setHash(hash []byte) {
    b.hash = hash
    b.dirty = false
}

// LeafNode representa um nó folha (terminação do caminho)
type LeafNode struct {
    BaseNode
    Path  []Nibble // Caminho compactado
    Value []byte   // Valor armazenado
}

// ExtensionNode representa um nó de extensão (caminho compartilhado)
type ExtensionNode struct {
    BaseNode
    Path []Nibble // Prefixo compartilhado
    Next Node     // Próximo nó
}

// BranchNode representa um nó de ramificação (16 filhos)
type BranchNode struct {
    BaseNode
    Children [16]Node // Um filho para cada nibble possível
    Value    []byte   // Valor se a chave terminar aqui
}

// MerklePatriciaTrie é a estrutura principal da árvore
type MerklePatriciaTrie struct {
    Root Node
    size int
}

// NewTrie cria uma nova árvore vazia
func NewTrie() *MerklePatriciaTrie {
    return &MerklePatriciaTrie{
        Root: nil,
        size: 0,
    }
}