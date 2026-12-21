#include <iostream>
#include <cmath>
#include <vector>
using I = long long;

I gcd(I a, I b) {
    while (b != 0) {
        I r = a % b;
        a = b;
        b = r;
    }
    return a;
}

I solve(int n) {
    std::vector<int> sf(n+1);
    for (int i = 1; i <= n; ++i) sf[i] = i;
    for (int i = 2; i*i <= n; ++i)
        for (int j = i*i; j <= n; j += i*i) sf[j] = sf[j/(i*i)];

    I total = 0;
    for (I u = 1; 4*u*u*u <= (I)n*n; ++u) {
        for (I v = u; ; ++v) {
            I high = n/(u+v);
            I bound = high*u/(u+2*v);
            I d = sf[u]*v;
            if (d > high*bound) break;
            if (gcd(u,v) != 1) continue;
            for (I r = (d+high-1)/high; r <= bound; ++r) {
                I h = gcd(r,d);
                I base = d/h * sf[r/h];
                if (base > high) continue;
                I low = (u+2*v)*r;
                I left = (I)std::sqrt((low-1)/(u*base));
                I right = (I)std::sqrt(high/base);
                if (base % 2 == 1)
                    total += (right+r%2)/2 - (left+r%2)/2;
                else if (r % 2 == 0)
                    total += right-left;
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
