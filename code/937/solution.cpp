#include <iostream>
#include <vector>
long long solve(int limit) {
    std::vector<bool> composite(limit/2+1), flip(limit+1);
    for (int p = 3; p <= limit; p += 2) {
        if (composite[p/2]) continue;
        bool small = p <= limit/p;
        if (small) {
            for (int j = p*p; j <= limit; j += 2*p) composite[j/2] = 1;
        }
        if (p%8 < 5) continue;
        int exponent = 0, old = 0;
        int square = small ? p*p : 0, nextSquare = square;
        for (int j = p; j <= limit; j += p) {
            ++exponent;
            if (j == nextSquare) {
                nextSquare += square;
                ++exponent;
                int q = j/square;
                while (q%p == 0) {
                    q /= p;
                    ++exponent;
                }
            }
            int next = __builtin_parity(exponent);
            if (old != next) flip[j].flip();
            old = next;
        }
    }

    // The ramified prime 2 contributes one binary shift, preserving parity.
    long long factorial = 1, total = 0;
    int odd = 0, twos = 0;
    for (int n = 1; n <= limit; ++n) {
        factorial = factorial*n % 1000000007;
        odd ^= flip[n];
        twos += __builtin_ctz(n);
        if (odd == __builtin_parity(twos)) total += factorial;
    }
    return total % 1000000007;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
