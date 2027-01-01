#include <iostream>
#include <algorithm>
#include <cmath>
#include <vector>
using Int = long long;
constexpr Int mod = 1031LL * 1031 * 1031 + 2;

Int solve(Int n) {
    int bound = 1;
    while ((Int)bound * bound * bound * bound <= 4*n) ++bound;
    std::vector<bool> cube(12*bound + 1);
    for (int i = 1; i*i*i <= 12*bound; ++i) cube[i*i*i] = true;

    std::vector<int> prime(bound), excluded(3*bound);
    for (int p = 2; p < bound; ++p) {
        if (!prime[p]) {
            for (int i = p; i < bound; i += p) prime[i] = p;
        }
    }

    Int sum = 0;
    for (int start = 1; start <= 2; ++start) {
        int div = start*start;
        int limit = 3*bound-1;
        for (int b = start; b < bound; b += 2) {
            while (limit > 0) {
                Int u = b+4*limit;
                if (b*u*u*u <= div*n) break;
                --limit;
            }
            if (limit == 0) break;
            int last = std::min(limit, 2*b+bound-1);
            // Tag excluded multiples with b, so no clearing pass is needed.
            for (int d = b; d > 1; ) {
                int p = prime[d];
                for (int i = p; i <= last; i += p) excluded[i] = b;
                while (d % p == 0) d /= p;
            }
            for (int a = 1; a <= last; ++a) {
                if (excluded[a] == b) continue;
                Int u = b + 4*a, v = std::abs(a - 2*b);
                Int x = b*u*u*u / div;
                Int y = 4LL*a*v*v*v / div;
                if (y == 0 || y > n) continue;
                if (div == 1 ? cube[b] && cube[4*a] : cube[2*b] && cube[a]) continue;

                Int q = n / std::max(x, y);
                Int t = (Int)std::sqrt(q);
                while ((t+1)*(t+1) <= q) ++t;
                while (t*t > q) --t;
                Int h = t*(t+1)/2, k = 2*t+1;
                if (k % 3 == 0) k /= 3;
                else h /= 3;
                sum = (sum + (x+y) % mod * (h % mod * k % mod)) % mod;
            }
        }
    }
    return sum;
}

int main() {
    std::cout << solve(1000000000000000) << '\n';
}
