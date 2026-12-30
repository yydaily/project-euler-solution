#include <cmath>
#include <iostream>
#include <vector>

const int MOD = 998244353;

long long triangle(long long x) {
    x %= MOD;
    return x*(x+1)/2 % MOD;
}

long long solve(long long n) {
    int cutoff = n < 10000000 ? (int)n : 10000000;
    std::vector<int> small(cutoff+1);
    for (int i = 1; i <= cutoff; ++i) small[i] = i;
    for (int p = 2; p <= cutoff; ++p)
        if (small[p] == p)
            for (int i = p; i <= cutoff; i += p) small[i] -= small[i]/p;
    for (int i = 1; i <= cutoff; ++i) small[i] = (small[i]+small[i-1]) % MOD;

    int last = (int)(n/(cutoff+1));
    std::vector<long long> large(last+1);
    for (int i = last; i >= 1; --i) {
        long long x = n/i, value = triangle(x);
        // Split d*j <= x at j = root. One division serves both sums.
        int root = (int)std::sqrt(x);
        for (int left = 1; left <= root; ++left) {
            long long q = x/left;
            int phi = small[left]-small[left-1];
            if (phi < 0) phi += MOD;
            value -= phi*(q-root);
            if (left > 1) value -= q <= cutoff ? small[(int)q] : large[i*left];
        }
        large[i] = (value%MOD+MOD)%MOD;
    }

    long long total = 0;
    for (long long left = 1; left <= n; ) {
        long long q = n/left, right = n/q;
        long long prefix = q <= cutoff ? small[(int)q] : large[(int)left];
        total += (triangle(right)-triangle(left-1))*prefix % MOD;
        left = right+1;
    }
    return (total%MOD+MOD)%MOD;
}

int main() {
    std::cout << solve(100000000000LL) << '\n';
}
