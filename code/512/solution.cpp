#include <cmath>
#include <iostream>
#include <vector>

long long solve(long long n) {
    if (n < 3) return (n+1)/2;

    // small[j] stores the totient sum over the first j odd numbers.
    int limit = (int)std::pow(n, 2.0/3);
    int size = (limit+1)/2;
    std::vector<long long> small(size+1);
    for (int j = 1; j <= size; j++) small[j] = 2*j-1;
    for (int p = 3; p <= limit; p += 2) {
        if (small[(p+1)/2] != p) continue;
        for (int j = (p+1)/2; j <= size; j += p) small[j] -= small[j]/p;
    }
    for (int j = 1; j <= size; j++) small[j] += small[j-1];

    // large[i] = G(floor(n/i)). Only odd i are reached from i=1.
    int last = (int)(n/(limit+1));
    std::vector<long long> large(last+1);
    for (int i = last%2 == 1 ? last : last-1; i > 0; i -= 2) {
        long long x = n/i, odds = (x+1)/2, total = odds*odds;
        for (long long d = 3; d <= x; ) {
            long long q = x/d, count = (x/q-d)/2+1;
            long long subtotal = q <= limit ? small[(int)((q+1)/2)] : large[(int)(i*d)];
            total -= count*subtotal;
            d += 2*count;
        }
        large[i] = total;
    }
    return large[1];
}

int main() {
    std::cout << solve(500000000) << '\n';
}
