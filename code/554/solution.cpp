#include <iostream>
#include <vector>
#include <map>

const long long MOD = 100000007;

long long inverse(long long x) {
    long long v = 1;
    for (long long e = MOD-2; e > 0; e >>= 1) {
        if ((e&1) != 0) v = v*x%MOD;
        x = x*x%MOD;
    }
    return v;
}

long long solve() {
    std::vector<long long> fib(91);
    std::map<int,long long> fact;
    fib[1] = 1;
    for (int i = 2; i <= 90; ++i) {
        fib[i] = fib[i-1]+fib[i-2];
        for (long long x = fib[i]; x > 0; x /= MOD) {
            int d = (int)(x%MOD);
            if (2*d >= MOD) break;
            fact[d] = fact[2*d] = 0;

        }
    }
    // Compute only the requested factorials in one increasing scan.
    int pos = 0;
    long long value = 1;
    for (auto& entry : fact) {
        while (pos < entry.first) value = value*(++pos)%MOD;
        entry.second = value;
    }
    long long total = 0;
    for (int i = 2; i <= 90; ++i) {
        long long central = 1;
        for (long long x = fib[i]; x > 0; x /= MOD) {
            int d = (int)(x%MOD);
            if (2*d >= MOD) {
                central = 0;
                break;
            }
            long long inv = inverse(fact[d]);
            central = central*fact[2*d]%MOD*inv%MOD*inv%MOD;
        }
        long long n = fib[i]%MOD;
        total = (total+8*central-3*n*n-2*n-7)%MOD;
    }
    return (total+MOD)%MOD;
}

int main() {
    std::cout << solve() << '\n';
}
