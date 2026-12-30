#include <iostream>
#include <vector>

const long long MOD = 987654321;

long long power(long long x, long long k) {
    long long value = 1;
    x = (x+MOD)%MOD;
    for (; k > 0; k >>= 1) {
        if ((k&1) != 0) value = value*x%MOD;
        x = x*x%MOD;
    }
    return value;
}

long long solve(int n, long long k) {
    // Index i represents the odd part 2*i+1.
    std::vector<unsigned char> omega((n+1)/2);
    for (int p = 3; p <= n; p += 2) {
        if (omega[p/2] != 0) continue;
        for (long long q = p; q <= n; q *= p)
            for (int j = (int)q/2; j < (n+1)/2; j += (int)q) ++omega[j];
    }

    std::vector<int> sg(24);
    for (int t = 1; t <= 23; t++) {
        std::vector<bool> seen(64);
        for (int a = 1; a < t; a++)
            for (int b = 1; b < t; b++) seen[sg[a]^sg[b]] = true;
        while (seen[sg[t]]) ++sg[t];
    }
    std::vector<long long> count(64);
    // For x = 2^a * m with m odd, Omega(x) = a + Omega(m).
    for (int a = 0, limit = n; limit > 0; ++a, limit /= 2)
        for (int i = a == 0 ? 1 : 0; i < (limit+1)/2; ++i)
            ++count[sg[a+omega[i]]];
    for (int step = 1; step < 64; step *= 2) {
        for (int i = 0; i < 64; i += 2*step) {
            for (int j = i; j < i+step; j++) {
                long long a = count[j], b = count[j+step];
                count[j] = a+b;
                count[j+step] = a-b;
            }
        }
    }
    // The zero XOR coefficient is the average of all transformed powers.
    long long losing = 0;
    for (long long x : count) losing = (losing+power(x,k))%MOD;
    for (int j = 0; j < 6; ++j) losing = (losing+losing%2*MOD)/2;
    return (power(n-1,k)+MOD-losing)%MOD;
}

int main() {
    std::cout << solve(10000000, 1000000000000LL) << '\n';
}
