#include <iostream>
#include <vector>
#include <cmath>

int gcd(int a, int b) {
    while (b != 0) {
        int t = a%b;
        a = b;
        b = t;
    }
    return a;
}
long long solve(int perimeter) {
    int s = perimeter/2, limit = (int)(s/std::sqrt(27));
    std::vector<std::vector<int>> legs(limit+1);

    // The minimum semiperimeter for this triple occurs when the other tangents are equal.
    for (int m = 2; m*m < s; m++) {
        for (int n = 1+m%2; n < m; n += 2) {
            int h = m*m+n*n;
            if (h >= s) break;
            int a = m*m-n*n, b = 2*m*n;
            int r = std::min(a,b), x = std::max(a,b);
            if (r > limit) continue;
            long long lower = 1LL*x*x + 2LL*r*(r+h);
            int copies = (int)(1LL*s*x/lower);
            if (copies == 0 || gcd(m, n) != 1) continue;
            for (int k = 1; k <= copies && k*r <= limit; k++) {
                legs[k*r].push_back(k*x);
            }
        }
    }

    long long total = 0;
    for (int r = 1; r <= limit; r++) {
        long long rr = (long long)r*r;
        for (int i = 0; i < (int)legs[r].size(); i++) {
            for (int j = 0; j <= i; j++) {
                long long x = legs[r][i], y = legs[r][j];
                if (x+y >= s) continue;
                long long num = rr*(x+y), den = x*y-rr;
                if (num%den != 0) continue;
                long long z = num/den;
                if (z > std::min(x,y) || x+y+z > s) continue;
                total += 2*(x+y+z) + (long long)std::sqrt(x*x+rr)
                         + (long long)std::sqrt(y*y+rr) + (long long)std::sqrt(z*z+rr);
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
