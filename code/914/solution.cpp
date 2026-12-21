#include <iostream>
#include <cmath>
#include <numeric>
using Int = long long;

Int solve() {
    const Int limit = 1999999999999999999LL;
    Int center = (Int)std::sqrt(limit * ((2-std::sqrt(2.0))/4));
    Int best = 0;
    for (int step : {-1, 1}) {
        for (Int n = center; n > 0 && 2*n*n < limit; n += step) {
            Int left = limit - n*n;
            Int m = (Int)std::sqrt((double)left);
            while (m*m > left) --m;
            while ((m+1)*(m+1) <= left) ++m;
            if (std::abs(n-center) > 2 && n*(m+1-n) <= best) break;
            if ((m+n) % 2 == 0) --m;
            while (n*(m-n) > best) {
                if (std::gcd(m,n) == 1) {
                    best = n*(m-n);
                    break;
                }
                m -= 2;
            }
        }
    }
    return best;
}

int main() {
    std::cout << solve() << '\n';
}
