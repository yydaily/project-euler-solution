#include <iostream>
#include <vector>

long long solve(int n) {
    const long long mod = 1000000007, inverse144 = 506944448;
    std::vector<bool> composite(n);
    for (int p = 2; p*p < n; ++p)
        if (!composite[p])
            for (int j = p*p; j < n; j += p) composite[j] = true;

    // A pair weight is 144 times the probability of an inversion.
    int choices[10]{}, weight[10][10]{};
    for (int a = 1; a <= 9; ++a)
        for (int u = 1; u <= a; ++u)
            if (a%u == 0) ++choices[a];
    for (int a = 1; a <= 9; ++a)
        for (int b = 1; b <= 9; ++b)
            for (int u = 2; u <= a; ++u)
                for (int v = 1; v < u; ++v)
                    if (a%u == 0 && b%v == 0)
                        weight[a][b] += 144/(choices[a]*choices[b]);

    long long right[10]{};
    long long ways = 1, scaled = 0;
    for (int p = n-1; p >= 2; --p) {
        if (composite[p]) continue;
        for (int x = p; x > 0; x /= 10) {
            int d = x%10;
            if (d == 0) continue;
            for (int b = 1; b <= 9; ++b) scaled += weight[d][b]*right[b];
            ++right[d];
            ways = ways*choices[d] % mod;
        }
    }
    return scaled%mod*ways%mod*inverse144%mod;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
