#include <iostream>
#include <vector>
#include <cmath>

long long lattice(long long x) {
    int r = (int)std::sqrt(x/2);
    long long total = 0;
    for (int a = 1; a <= r; ++a)
        total += (long long)std::sqrt(x-(long long)a*a);
    return 2*total-(long long)r*r+(long long)std::sqrt(x);
}

long long solve(long long n) {
    int limit = (int)std::sqrt(n);
    std::vector<short> coeff(limit+1, 1);
    std::vector<bool> composite(limit+1);

    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        // Local coefficients of the Gaussian Mobius sum grouped by norm.
        int first = p == 2 ? -1 : (p%4 == 1 ? -2 : 0);
        int second = p == 2 ? 0 : (p%4 == 1 ? 1 : -1);
        for (int j = p; j <= limit; j += p) {
            composite[j] = true;
            int t = j/p;
            if (t%p != 0) coeff[j] *= first;
            else if ((t/p)%p != 0) coeff[j] *= second;
            else coeff[j] = 0;
        }
    }
    long long total = 0, last = 0, points = 0;
    for (int d = 1; d <= limit; ++d) {
        if (coeff[d] == 0) continue;
        long long x = n/((long long)d*d);
        if (x != last) {
            last = x;
            points = lattice(x);
        }
        total += coeff[d]*points;
    }
    return total;
}

int main() {
    std::cout << solve(100000000000000LL) << '\n';
}
