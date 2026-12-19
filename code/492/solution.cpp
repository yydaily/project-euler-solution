#include <iostream>
#include <vector>
#include <cmath>

long long residue(long long p, long long n) {
    // The roots are either in F_p or exchanged by Frobenius.
    long long r = p%13;
    bool split = r == 1 || r == 3 || r == 4 || r == 9 || r == 10 || r == 12;
    long long period = split ? p-1 : p+1;
    long long exponent = 1, base = 2;
    for (long long k = n-1; k > 0; k >>= 1) {
        if ((k&1) != 0) exponent = exponent*base%period;
        base = base*base%period;
    }

    // Consecutive traces V(j) and V(j+1).
    long long a = 2, b = 11, bit = 1;
    while (bit <= exponent) bit *= 2;
    for (bit >>= 1; bit > 0; bit >>= 1) {
        long long cross = (a*b-11+p)%p;
        if ((exponent&bit) != 0) {
            a = cross;
            b = (b*b-2+p)%p;
        } else {
            a = (a*a-2+p)%p;
            b = cross;
        }
    }
    long long inv6 = p%6 == 1 ? (5*p+1)/6 : (p+1)/6;
    return (a-5+p)*inv6%p;
}

long long solve(int x, int y, long long n) {
    int limit = (int)std::sqrt(x+y);
    std::vector<bool> small(limit+1), composite(y+1);
    for (int p = 2; p <= limit; p++) {
        if (small[p]) continue;
        for (int j = p*p; j <= limit; j += p) small[j] = true;
        for (int j = (p-x%p)%p; j <= y; j += p) composite[j] = true;
    }
    long long total = 0;
    for (int i = 0; i <= y; i++)
        if (!composite[i]) total += residue(x+i, n);
    return total;
}

int main() {
    std::cout << solve(1000000000, 10000000, 1000000000000000LL) << '\n';
}
