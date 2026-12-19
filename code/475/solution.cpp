#include <iostream>
#include <vector>

constexpr long long MOD = 1000000007;

long long solve(int n) {
    int groups = n/4, trios = n/3;
    std::vector<long long> fact(n+1);
    std::vector<long long> inv(n+1);
    std::vector<long long> free(trios+1);
    std::vector<long long> choose(groups+1);
    std::vector<long long> coeff(2*groups+1);
    fact[0] = inv[1] = free[0] = choose[0] = coeff[0] = 1;
    for (int i = 1; i <= n; i++) {
        fact[i] = fact[i-1]*i%MOD;
        if (i > 1) inv[i] = MOD-MOD/i*inv[(int)(MOD%i)]%MOD;
    }
    for (int i = 1; i <= trios; i++)
        free[i] = free[i-1]*inv[i]%MOD*inv[6]%MOD;
    for (int i = 1; i <= groups; i++)
        choose[i] = choose[i-1]*(groups-i+1)%MOD*inv[i]%MOD*8%MOD;

    long long total = 0;
    for (int k = 0; k <= groups; k++) {
        int t = groups-k;
        // coeff[d] is the coefficient of x^d in (1-6x+3x^2)^k.
        for (int d = 0; d <= 2*k && d+t <= trios; d++) {
            int singles = n-3*t-2*d;
            long long count = fact[singles]*free[trios-d-t]%MOD;
            total = (total+choose[t]*coeff[d]%MOD*count)%MOD;
        }
        if (k == groups) break;
        for (int d = 2*k+2; d >= 1; d--) {
            long long v = coeff[d]-6*coeff[d-1]+6*MOD;
            if (d >= 2) v += 3*coeff[d-2];
            coeff[d] = v%MOD;
        }
    }
    return total;
}

int main() {
    std::cout << solve(600) << '\n';
}
