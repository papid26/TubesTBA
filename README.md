# Tugas Proyek DFA untuk Potongan Kode Bahasa C++

## Anggota Kelompok
- Rafidh Fitrah Uluelang (108072530012)
- Haziel Agalio Sapury (108072530007)
- Ritchie Prudence Mulia Pribadi (108072500040)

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

- Contoh Input: 
```teks
total = (harga + 500) * jumlah;
```

- Contoh Output: 
```teks
["total", "=", "(", "harga", "+", "500", ")", "*", "jumlah", ";"]
```


2. Fungsi Multi-DFA (Klasifikasi Menjadi Token)

- Contoh Input ([]string dari Tahap 1):
```teks
["total", "=", "(", "harga", "+", "500", ")", "*", "jumlah", ";"]
```

- Contoh Output:
```teks
[VAR, ASSIGN, LPAREN, ID, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, ID, SEMI]
```

- Contoh Kasus Gagal di Tahap Multi-DFA:
Jika salah satu input seperti "2total" diuji ke seluruh fungsi DFA menghasilkan rejected (dfaKeyword -> rejected, dfaVariable -> rejected, dfaInteger -> rejected, dst.).Karena semua return rejected, proses berhenti dan langsung output Syntax Error.

## UI Program CLI
Program dijalankan melalui terminal dengan argumen path file.cpp:

```teks
go run path/to/input.cpp
```
Program mencetak token-token dari kode tersebut pada stdout seperti:

```teks
VAR, ASSIGN, LPAREN, ID, ARITH_OP, INT_LIT, RPAREN, ARITH_OP, ID, SEMI]
```

atau

```teks
syntax error
```

## Contoh case (Acuan Perancangan CFG)
- Test Case Valid (Accepted)
```teks
total = ( ( harga + 500 ) * jumlah );
```

- Test Case Tidak Valid (Rejected)
```teks
2total = 10 + 3.14;
```

## Pengumpulan
Tugas yang dibuat antara lain: 
1. Rancangan DFA untuk pengenal sintaks dan varibel dalam bentuk STD (manual); 
2. Kode-kode berisi komponen compilernya (Splitter dan Multi-DFA); 
3. Kode main untuk memproses sebuah file example.cpp.
