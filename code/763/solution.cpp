#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

long long solve(int n) {
    const long long mod = 1000000000;
    int w = (int)std::sqrt(n) + 3;
    std::vector<std::vector<long long>> a(w, std::vector<long long>(w*w/2)), b = a;
    std::vector<long long> history(w);
    long long q = history[0] = 1;
    for (int t = 1; t < n; ++t) {
        int row = t % w;
        if (t >= 3) {
            int s = (t-2) % w;
            a[row][0] = b[row][0] = (history[(t-3)%w] + 4*a[s][0]
                                    + 2*a[s][1] + b[s][1]) % mod;
        }
        q = (3*q + 3*a[row][0]) % mod;
        history[row] = q;
        for (int l = 1; (l+2)*(l+3)/2 <= t && t+(l+1)*(l+2)/2 <= n; ++l) {
            int s = (t-l-2) % w;
            int first = l*(l-1)/2 + 1, last = first+l-1;
            for (int i = first; i <= last; ++i) {
                int edge = i == last ? 1 : 0;
                int down = i-l+1-edge, up = i+l+1, j = i+1-edge;
                a[row][i] = (a[s][i] + b[s][last+1] + a[s][up]
                           + a[s][down] + b[s][first] + a[s][j]) % mod;
                b[row][i] = (b[s][i] + b[s][up] + b[s][down] + b[s][j]
                           + (1+edge)*(a[s][last+1] + a[s][first])) % mod;
            }
        }
    }
    return q;
}

int main() {
    std::cout << solve(10000) << '\n';
}
