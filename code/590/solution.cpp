#include <iostream>
#include <vector>
#include <map>

const long long MOD = 1000000000;

long long solve(int n) {
    std::vector<bool> composite(n+1);
    std::map<long long, long long> weights{{2, 1}};

    int singles = 0;
    for (int p = 2; p <= n; ++p) {
        if (composite[p]) continue;
        if (p > n/p) {
            ++singles;
            continue;
        }
        for (int j = p*p; j <= n; j += p) composite[j] = true;
        int e = 1;
        for (int power = p; power <= n/p; power *= p) ++e;
        std::map<long long, long long> next;
        for (auto [v, w] : weights) {

            long long reduced = 1;
            for (int j = 0; j < e; ++j) reduced = reduced*v%MOD;
            long long full = reduced*v%MOD;
            next[full] = (next[full]+w)%MOD;
            next[reduced] = (next[reduced]-w+MOD)%MOD;
        }
        weights.swap(next);
    }

    // Coefficients of (z-1)^singles, with no modular division.
    std::vector<long long> coeff(singles+1);
    coeff[0] = 1;
    for (int i = 1; i <= singles; ++i) {
        for (int j = i; j > 0; --j) coeff[j] = (coeff[j-1]-coeff[j]+MOD)%MOD;
        coeff[0] = MOD-coeff[0];
    }
    long long total = 0;
    for (auto [key, w] : weights) {
        long long v = key;
        long long subtotal = 0;
        for (long long c : coeff) {
            subtotal = (subtotal + c*v)%MOD;
            v = v*v%MOD;
        }
        total = (total + w*subtotal)%MOD;
    }
    return total;
}

int main() {
    std::cout << solve(50000) << '\n';
}
