#include <iostream>
#include <stdexcept>

using Word = unsigned long long;

Word valuation(Word n) {
    Word m = n+1, numerator = 1, sum = 0;
    for (int j = 0; j < 64; ++j) {
        Word k = m+j;
        if (j > 0) {
            sum *= k >> __builtin_ctzll(k);
            numerator *= 1-2*k;
        }
        int shift = j + __builtin_popcountll(k);
        if (shift < 64) sum += numerator << shift;
    }
    if (!sum) throw std::overflow_error("Increase precision");
    return m + __builtin_ctzll(sum);
}

Word solve(int limit) {
    Word total = 0;
    for (Word i = 1; i <= (Word)limit; ++i) total += valuation(i*i*i);
    return total;
}

int main() {
    std::cout << solve(10000) << '\n';
}
