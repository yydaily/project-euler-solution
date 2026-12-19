#include <iostream>
#include <vector>

const int MOD = 1000000007;

long long power(long long a, long long e) {
    long long result = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) result = result*a%MOD;
        a = a*a%MOD;
    }
    return result;
}

long long solve(int k, long long n) {
    std::vector<int> inv(k+1);
    inv[1] = 1;
    long long exponent = (n+1)%(MOD-1);
    long long total = 0, choose = 1, t = 0;
    for (int j = 0; j < k; ++j) {
        if (j >= 2) inv[j] = MOD-(int)((long long)(MOD/j)*inv[MOD%j]%MOD);
        if (j > 0) choose = choose*(k+2-j)%MOD*inv[j]%MOD;
        long long words = 1;
        if (j == 1) words = (n+1)%MOD;
        else if (j >= 2) words = (power(j, exponent)-1)*inv[j-1]%MOD;
        long long signedTerm = (k-j)%2 == 0 ? choose : -choose;
        t = (t+(j == 0 ? 1 : 0)+signedTerm+MOD)*500000004%MOD;
        long long weight = 1-t;
        total += weight*words%MOD;
    }
    return (total%MOD+MOD)%MOD;
}

int main() {
    std::cout << solve(10000000, 1000000000000LL) << '\n';
}
