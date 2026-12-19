#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>

const long long MOD = 1000000000;

long long solve(long long n) {
    long long total = 0;
    for (long long h = 2; h <= n; h *= 2) {
        long long m = std::min(h,n-h+1);
        long long pairs = m%2 == 0 ? m/2%MOD*((m-1)%MOD)%MOD
                              : m%MOD*((m-1)/2%MOD)%MOD;
        total = (total+pairs*((2*h-3)%MOD)+pairs*((m-1)%MOD))%MOD;
        // Each bit contributes once per pair with different bits.
        for (long long bit = 1; bit < m; bit *= 2) {
            long long tail = m%(2*bit);
            long long ones = m/(2*bit)*bit+(tail > bit ? tail-bit : 0);
            total = (total+bit%MOD*(ones%MOD)%MOD*((m-ones)%MOD))%MOD;
        }
        // Remove the pairs (2j, 2j+1) with XOR equal to one.
        long long q = m/2;
        total = (total-q%MOD*((2*h-1)%MOD)-2*(q%MOD)*((q-1)%MOD))%MOD;
    }
    return (total+MOD)%MOD;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(1000000000000000000LL) << '\n';
}
