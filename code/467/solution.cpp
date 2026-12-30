#include <cstdint>
#include <iostream>
#include <vector>

int solve(int n) {
    std::vector<int> a(n);
    std::vector<int> b(n);
    for (int limit = 16; ; limit *= 2) {
        std::vector<bool> composite(limit+1);
        int p = 0, c = 0;
        for (int i = 2; i <= limit; i++) {
            int digit = (i-1)%9+1;
            if (!composite[i]) {
                if (p < n) a[p++] = digit;
                for (int k = i+i; k <= limit; k += i) composite[k] = true;
            } else if (c < n) b[c++] = digit;
        }
        if (p == n && c == n) break;
    }

    // Bit k represents column n-1-k. Store the horizontal differences of LCS.
    using Word = std::uint64_t;
    const int words = (n+63)/64;
    std::vector<std::vector<Word>> same(10, std::vector<Word>(words));
    auto greater = same;
    for (int k = 0; k < n; k++) {
        int digit = b[n-1-k];
        Word bit = Word(1) << (k%64);
        same[digit][k/64] |= bit;
        for (int d = 1; d < digit; d++) greater[d][k/64] |= bit;
    }
    std::vector<Word> row(words), takeA(n*words);
    for (int i = n-1; i >= 0; i--) {
        Word borrow = 0;
        for (int w = 0; w < words; w++) {
            Word prev = row[w], match = same[a[i]][w];
            Word sub = match & ~prev;
            Word diff = prev - sub - borrow;
            borrow = prev < sub || (prev == sub && borrow);
            row[w] = (prev | match) & diff;
            takeA[i*words+w] = row[w] | (greater[a[i]][w] & ~diff);
        }
    }

    long long value = 0;
    int i = 0, j = 0;
    while (i < n || j < n) {
        int digit, k = n-1-j;
        if (i < n && j < n && a[i] == b[j]) {
            digit = a[i++];
            j++;
        } else if (j == n || (i < n && (takeA[i*words+k/64] >> (k%64) & 1))) digit = a[i++];
        else digit = b[j++];
        value = (10*value+digit)%1000000007;
    }
    return (int)value;
}

int main() {
    std::cout << solve(10000) << '\n';
}
