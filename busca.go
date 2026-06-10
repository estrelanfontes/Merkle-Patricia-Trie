// Get busca um valor pela chave
func (t *MerklePatriciaTrie) Get(key []byte) ([]byte, error) {
    if t.Root == nil {
        return nil, nil
    }
    
    nibbles := BytesToNibbles(key)
    return t.get(t.Root, nibbles)
}

// get é a função recursiva de busca
func (t *MerklePatriciaTrie) get(node Node, path []Nibble) ([]byte, error) {
    if node == nil {
        return nil, nil
    }
    
    switch n := node.(type) {
    case *LeafNode:
        // Verifica se o caminho da folha corresponde
        if bytes.Equal(encodePath(n.Path, true), encodePath(path, true)) {
            return n.Value, nil
        }
        return nil, nil
        
    case *ExtensionNode:
        // Verifica prefixo
        if len(path) < len(n.Path) {
            return nil, nil
        }
        
        // Compara prefixo
        for i := 0; i < len(n.Path); i++ {
            if path[i] != n.Path[i] {
                return nil, nil
            }
        }
        
        // Continua busca no próximo nó
        return t.get(n.Next, path[len(n.Path):])
        
    case *BranchNode:
        if len(path) == 0 {
            return n.Value, nil
        }
        
        nextNibble := path[0]
        return t.get(n.Children[nextNibble], path[1:])
        
    default:
        return nil, fmt.Errorf("unknown node type")
    }
}

// Has verifica se uma chave existe na árvore
func (t *MerklePatriciaTrie) Has(key []byte) (bool, error) {
    value, err := t.Get(key)
    if err != nil {
        return false, err
    }
    return value != nil, nil
}