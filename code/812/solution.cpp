#include <iostream>
#include <vector>

constexpr int MOD = 998244353;

int add(int x, int y) {
    int s = x+y;
    return s >= MOD ? s-MOD : s;
}

int solve(int n) {
    // Powers of two: track the parity of the multiplicity at zero.
    std::vector<int> even(n+1), odd(n+1), f(n+1);
    even[0] = 1;
    for (int w = 2; w <= n; w *= 2) {
        for (int i = w; i <= n; ++i) {
            even[i] = add(even[i], odd[i-w]);
            odd[i] = add(odd[i], even[i-w]);
        }
    }
    f[0] = 1;
    for (int i = 1; i <= n; ++i) f[i] = add(even[i], odd[i-1]);
    for (int w = 1; w <= 2; ++w) {
        for (int i = w; i <= n; ++i) f[i] = add(f[i], f[i-w]);
    }

    int limit = 8*n;
    std::vector<int> phi(limit+1);
    for (int i = 1; i <= limit; ++i) phi[i] = i;
    for (int p = 2; p <= limit; ++p) {
        if (phi[p] != p) continue;
        for (int j = p; j <= limit; j += p) phi[j] -= phi[j]/p;
    }
    // Each odd part contributes a chain of doubling weights.
    for (int m = 3; m <= limit; m += 2) {
        for (int w = phi[m]/2; w <= n; w *= 2) {
            for (int i = w; i <= n; ++i) f[i] = add(f[i], f[i-w]);
        }
    }
    return f[n];
}

int main() {
    std::cout << solve(10000) << '\n';
}
