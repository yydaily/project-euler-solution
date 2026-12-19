#include <iostream>
#include <vector>

const long long MOD = 987654321;

long long solve(long long n) {
    long long survivor = 1, total = 1, bit = 1;
    while (bit <= n/2) bit *= 2;
    while (bit > 1) {
        long long m = (n/bit)%MOD;
        bit /= 2;
        // P(2m) = P(2m+1). First count both, then remove the extra term if needed.
        survivor = 2*(m+1-survivor+MOD)%MOD;
        total = (1+2*m*(m+3)-4*total+4*MOD)%MOD;
        if ((n&bit) == 0) total = (total-survivor+MOD)%MOD;
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}
