# Tugas Proyek DFA untuk Potongan Kode Bahasa C++

## Gambaran Umum
Rancang sebuah compiler menggunakan bahasa Go untuk memvalidasi source code dalam subset Bahasa C++. Program melakukan pengecekan penulisan variabel/kode menggunakan multi-DFA.

## FLowchart Alur Kerja Program
```teks
             --------------
            / File Input /
           --------------
                 |
           --------------
           | 1. Fungsi  |
           |    Split   |
           --------------
                 |      Output 
                 |     []String
           --------------
           | 1. Fungsi  |
           | Multi-DFA  |
           --------------
     Ada str     |     Semua 
     rejected    |     str Acc
          ----------------------      
          |                    |
  ------------------    -----------------
 /     Output     /    /     Output    /
/ "Syntax Error" /    /    []Token    /
-----------------    -----------------

```

## Daftar Modul Multi-DFA & 7 Token Terminal
setiap string dicek secara berurutan sesuai prioritas oleh fungsi-fungsi DFA yang mengembalikan token terminalnya atau rejected (jika tidak ada yang sesuai):
```teks
┌───────────┬──────────────┬────────────────────────────────────────────┬─────────────────┐
│ Prioritas │ Fungsi DFA   │ Pola yang Diterima (Accept)                │ Token Terminal  │
├───────────┼──────────────┼────────────────────────────────────────────┼─────────────────┤
│     1     │ dfaVariable  │ Diawali huruf (a-z, A-Z) atau _, diikuti 0 │ VAR             │
│           │              │ atau lebih huruf, digit (0-9), atau _      │                 │
├───────────┼──────────────┼────────────────────────────────────────────┼─────────────────┤
│     2     │ dfaInteger   │ Satu atau lebih digit (0-9)                │ INT_LIT         │
├───────────┼──────────────┼────────────────────────────────────────────┼─────────────────┤
│     3     │ dfaAssignOp  │ Karakter tunggal "="                       │ ASSIGN          │
├───────────┼──────────────┼────────────────────────────────────────────┼─────────────────┤
│     4     │ dfaArithOp   │ Karakter tunggal "+", "-", "*", atau "/"   │ ARITH_OP        │
├───────────┼──────────────┼────────────────────────────────────────────┼─────────────────┤
│     5     │ dfaDelimiter │ Karakter tunggal "(", ")", atau ";"        │ LPAREN, RPAREN, │
│           │              │                                            │ SEMI            │
└───────────┴──────────────┴────────────────────────────────────────────┴─────────────────┘
```

## Contoh Input & Output Masing-2 Fungsi

1. Fungsi Split
Contoh Input: 
```teks
total = (harga + 500) * jumlah;
```

Contoh Output: 
```teks
["total", "=", "(", "harga", "+", "500", ")", "*", "jumlah", ";"]
```


2. Fungsi Multi-DFA (Klasifikasi Menjadi Token)
