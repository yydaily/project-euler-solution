#include <iostream>
#include <vector>
#include <cmath>
#include <stdexcept>

long long solve(int target) {
    int limit = (int)std::sqrt(1e15-1);
    std::vector<char> composite(limit/2+1);
    composite[0] = true;
    for (int p = 3; p*p <= limit; p += 2) {
        if (composite[p/2]) continue;
        for (int j = p*p; j <= limit; j += 2*p) composite[j/2] = true;
    }
    long long total = 0;
    for (long long scale = 10; scale <= limit; scale *= 10) {
        for (int lead = 1; lead <= 9; lead += 8) {
            long long first = (lead == 1 ? scale : 3*scale) + 1;
            long long stop = (lead+1)*scale*scale;
            for (long long p = first; p*p < stop; p += 2) {
                if (composite[p/2]) continue;
                long long square = p*p, rev = 0;
                for (long long v = square; v > 0; v /= 10) rev = rev*10 + v%10;
                if (rev == square) continue;
                long long q = (long long)std::sqrt(rev);
                if (q*q == rev && !composite[q/2]) {
                    total += square;
                    if (--target == 0) return total;
                }
            }
        }
    }
    throw std::logic_error("Increase square bound");
}

int main() {
    std::cout << solve(50) << '\n';
}
