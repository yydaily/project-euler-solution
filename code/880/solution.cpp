#include <iostream>
#include <algorithm>
#include <cmath>
#include <numeric>
#include <vector>
using Int = long long;
constexpr Int mod = 1031LL * 1031 * 1031 + 2;

Int solve(Int n) {
    int bound = 1;
    while ((Int)bound * bound * bound * bound <= 4*n) ++bound;
    std::vector<bool> cube(12*bound + 1);
    for (int i = 1; i*i*i <= 12*bound; ++i) cube[i*i*i] = true;

    Int sum = 0;
    for (int b = 1; b < bound; ++b) {
        int div = b % 2 == 0 ? 4 : 1;
        for (int a = 1; a < 2*b + bound; ++a) {
            Int u = b + 4*a, v = std::abs(a - 2*b);
            Int x = b*u*u*u / div;
            if (x > n) break;
            Int y = 4LL*a*v*v*v / div;
            if (y == 0 || y > n || std::gcd(a,b) != 1) continue;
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
    return sum;
}

int main() {
    std::cout << solve(1000000000000000) << '\n';
}
