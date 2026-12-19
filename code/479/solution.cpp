#include <iostream>
#include <vector>

constexpr long long MOD = 1000000007;

long long power(long long a, int n) {
    long long result = 1;
    while (n > 0) {
        if ((n & 1) != 0) result = result*a%MOD;
        a = a*a%MOD;
        n >>= 1;
    }
    return result;
}

long long solve(int n) {
    std::vector<long long> inv(n+1);
    inv[1] = 1;
    long long sum = 0;
    for (int k = 2; k <= n; k++) {
        // MOD = q*k+r gives inv(k) = -q*inv(r) modulo MOD.
        inv[k] = MOD-MOD/k*inv[(int)(MOD%k)]%MOD;
        long long a = (MOD+1-(long long)k*k%MOD)%MOD;
        long long factor = inv[k]*inv[k]%MOD;
        long long series = a*(MOD+1-power(a,n))%MOD;
        sum = (sum+series*factor)%MOD;
    }
    return sum;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
