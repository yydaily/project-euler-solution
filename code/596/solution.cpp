#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long divisorSum(long long x, long long root) {
    long long total = 0;
    for (long long i = 1; i <= root; ++i) {
        long long q = x/i%MOD;
        total = (total + i*q + q*(q+1)/2)%MOD;
    }
    long long overlap = root*(root+1)/2%MOD*root%MOD;
    return (total + MOD - overlap)%MOD;
}

long long solve(long long r) {
    long long sum = divisorSum(r*r, r) - 4*divisorSum(r*r/4, r/2);
    return (1 + 8*sum + 32*MOD)%MOD;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
