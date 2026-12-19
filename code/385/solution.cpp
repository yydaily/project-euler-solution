#include <algorithm>
#include <cmath>
#include <iostream>
#include <numeric>
using namespace std;
using i64 = long long;

i64 solve(i64 limit) {
    i64 total = 0;
    // Sort the primitive x-coordinates, with w determined by the centroid.
    for (int u = -7; u <= 7; ++u) {
        for (int v = u; v <= 7; ++v) {
            int w = -u-v;
            if (v > w || gcd(u, v) != 1) continue;
            int q = u*u + u*v + v*v;
            if (39 % q) continue;
            int d = 39/q, width = max(-u, w), height = w-u;
            int copies = (u == v || v == w) ? 1 : 2;
            // Each orbit of k^2 - 3*m^2 = d has one seed with k > 2*m.
            for (int seed = 0; seed*seed <= d; ++seed) {
                i64 m = seed, k = sqrt(d + 3*m*m);
                if (k <= 2*m || k*k - 3*m*m != d) continue;
                while (k*width <= limit && m*height <= limit) {
                    total += copies * 3*q*k*m;
                    i64 next = 2*k + 3*m;
                    m = k + 2*m;
                    k = next;
                }
            }
        }
    }
    return total;
}

int main() {
    cout << solve(1000000000) << '\n';
}
