# Booklet Creator

Aplicación CLI en Go para convertir PDFs al formato booklet, ideal para imprimir y encuadernar libros caseros.

## ¿Qué es un booklet?

Un booklet reorganiza las páginas de un PDF para que al imprimirlas en hojas A4 apaisadas a doble faz, puedas doblarlas por la mitad y obtener cuadernillos con las páginas en orden.

```
Hoja A4 apaisada:
┌─────────────┬─────────────┐
│   Página    │   Página    │
│   última    │   primera   │
└─────────────┴─────────────┘
         (doblar aquí)
```

## Instalación

```bash
# Clonar el repositorio
git clone https://github.com/luca/free-booklet-creator.git
cd free-booklet-creator

# Compilar
go build -o booklet-creator .
```

## Uso

```bash
./booklet-creator -input <archivo.pdf> -sheets <hojas_por_booklet> [-output <salida.pdf>]
```

### Parámetros

| Parámetro | Requerido | Descripción |
|-----------|-----------|-------------|
| `-input`  | Sí | Ruta al PDF original (páginas A5) |
| `-sheets` | Sí | Cantidad de hojas por booklet |
| `-output` | No | Ruta del PDF de salida (default: `input_booklet.pdf`) |

### Ejemplos

```bash
# Libro de 100 páginas en booklets de 5 hojas (20 páginas c/u)
./booklet-creator -input libro.pdf -sheets 5

# Especificando archivo de salida
./booklet-creator -input novela.pdf -sheets 4 -output novela_para_imprimir.pdf
```

## Cálculo de hojas por booklet

Cada hoja tiene 4 páginas del PDF original (2 por lado). Para decidir cuántas hojas usar:

| Hojas | Páginas por booklet | Grosor aproximado |
|-------|---------------------|-------------------|
| 3     | 12 páginas          | Muy fino |
| 4     | 16 páginas          | Fino |
| 5     | 20 páginas          | Normal |
| 6     | 24 páginas          | Grueso |
| 8     | 32 páginas          | Muy grueso |

**Tip:** Para libros largos, usa 4-5 hojas por booklet. Más hojas dificultan el doblado.

## Instrucciones de impresión

1. **Abrir el PDF generado** en tu visor de PDFs

2. **Configurar la impresora:**
   - Tamaño de papel: A4
   - Orientación: Apaisado (Landscape)
   - Doble faz: Sí
   - Voltear por: **Borde corto** (short edge)

3. **Imprimir** todas las páginas

4. **Armar los booklets:**
   - Separar las hojas de cada booklet
   - Apilar las hojas en orden
   - Doblar el grupo por la mitad
   - Repetir para cada booklet

5. **Encuadernar:**
   - Coser o engrapar los booklets por el lomo
   - Pegar los booklets entre sí para formar el libro

## Ejemplo visual

Para un booklet de 2 hojas (8 páginas):

```
Hoja 1 - Frente:  [8] [1]
Hoja 1 - Reverso: [2] [7]
Hoja 2 - Frente:  [6] [3]
Hoja 2 - Reverso: [4] [5]
```

Al doblar e intercalar, las páginas quedan: 1, 2, 3, 4, 5, 6, 7, 8

## Notas

- El PDF de entrada debe tener páginas tamaño A5 (o serán escaladas)
- Si las páginas no completan un booklet, se agregan páginas en blanco al final
- El output es un único PDF con todos los booklets concatenados

## Dependencias

- [pdfcpu](https://github.com/pdfcpu/pdfcpu) - Manipulación de PDFs
- [gofpdf](https://github.com/jung-kurt/gofpdf) - Generación de páginas en blanco
