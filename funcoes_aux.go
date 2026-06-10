// BytesToNibbles converte bytes para nibbles
func BytesToNibbles(data []byte) []Nibble {
    nibbles := make([]Nibble, len(data)*2)
    for i, b := range data {
        nibbles[i*2] = Nibble(b >> 4)
        nibbles[i*2+1] = Nibble(b & 0x0F)
    }
    return nibbles
}

// NibblesToBytes converte nibbles para bytes
func NibblesToBytes(nibbles []Nibble) []byte {
    if len(nibbles) == 0 {
        return []byte{}
    }
    
    // Se número ímpar de nibbles, adiciona padding no início
    padded := make([]Nibble, len(nibbles))
    copy(padded, nibbles)
    
    if len(padded)%2 != 0 {
        padded = append([]Nibble{0}, padded...)
    }
    
    result := make([]byte, len(padded)/2)
    for i := 0; i < len(result); i++ {
        result[i] = byte(padded[i*2]<<4) | byte(padded[i*2+1])
    }
    return result
}

// commonPrefixLength encontra o tamanho do prefixo comum entre dois caminhos
func commonPrefixLength(a, b []Nibble) int {
    maxLen := len(a)
    if len(b) < maxLen {
        maxLen = len(b)
    }
    
    for i := 0; i < maxLen; i++ {
        if a[i] != b[i] {
            return i
        }
    }
    return maxLen
}

// encodePath codifica o caminho com prefixo (leaf=0x20, extension=0x00)
func encodePath(path []Nibble, isLeaf bool) []Nibble {
    encoded := make([]Nibble, len(path)+1)
    copy(encoded[1:], path)
    
    if isLeaf {
        encoded[0] = 0x20 | Nibble(len(path)%2)
    } else {
        encoded[0] = 0x00 | Nibble(len(path)%2)
    }
    
    // Se comprimento for ímpar, move primeiro nibble para o início
    if len(path)%2 == 1 {
        encoded = encoded[1:]
    }
    
    return encoded
}

// decodePath decodifica o caminho e retorna (path, isLeaf)
func decodePath(encoded []Nibble) ([]Nibble, bool) {
    if len(encoded) == 0 {
        return []Nibble{}, false
    }
    
    prefix := encoded[0]
    isLeaf := (prefix & 0x20) != 0
    hasOddLen := (prefix & 0x01) != 0
    
    var path []Nibble
    if hasOddLen {
        path = encoded[1:]
    } else {
        path = encoded[1:]
    }
    
    return path, isLeaf
}

// hashNode calcula o hash SHA256 do nó (simplificado para exemplo)
func hashNode(node Node) []byte {
    hasher := sha256.New()
    hasher.Write([]byte(node.String()))
    return hasher.Sum(nil)
}