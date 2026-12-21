#include <iostream>
#include <vector>
using Int = long long;

Int sector(Int limit) {
    Int x = 1;
    while (x*x <= limit) ++x;
    Int y = x-1, count = 0;
    for (Int i = 1; i < x; ++i) {
        while (i*i + i*y + y*y > limit) --y;
        count += y + 1;
    }
    return count;
}

Int solve(int n) {
    std::vector<int> factor(n+1);
    for (int p = 2; p <= n; ++p) {
        if (factor[p] == 0)
            for (int j = p; j <= n; j += p) factor[j] = p;
    }
    std::vector<Int> w(n+1), v(n+1);
    for (int i = 1; i <= n; ++i) {
        int t = i, power = 1;
        while (t % 3 == 0) {
            t /= 3;
            power += 2;
        }
        int delta = t % 3 == 1 ? 1 : -1;
        int tau = 1;
        while (t > 1) {
            int p = factor[t], e = 1;
            while (t % p == 0) {
                t /= p;
                e += 2;
            }
            tau *= e;
            if (p % 3 == 1) delta *= e;
        }
        w[i] = 3 * ((tau + delta) / 2) - 2;
        v[i] = 3 * tau * power - 2 - w[i];
    }

    Int total = 0;
    for (int i = 1; i <= n; ++i) {
        // Invert the contributions from nonprimitive lattice vectors.
        for (int j = 2*i; j <= n; j += i) {
            w[j] -= w[i];
            v[j] -= v[i];
        }
        Int limit = (Int)n*n / ((Int)i*i);
        if (w[i] != 0) total += w[i] * sector(limit);
        if (v[i] != 0) total += v[i] * sector(limit / 3);
    }
    return 2 * total;
}

int main() {
    std::cout << solve(2000000) << '\n';
}
