#include <iostream>
#include <vector>

long long solve(long long limit) {
    const long long mod = 87654321, blocks = 1216562, period = 6*blocks;
    const long long inverse = 75785356; // inverse of 200*blocks modulo mod
    int base[] = {84, 116, 148, 180, 214, 250};
    long long power = 128, total = 0;
    for (long long t = 0; t < blocks; t++) {
        for (int j = 0; j < 6; j++) {
            long long n = 6+6*t+j;
            if (n > limit) return total;
            // Shift by whole periods to the first divisible value.
            long long shift = (power-2-base[j]-200*t)*inverse%mod;
            if (shift < 0) shift += mod;
            long long first = n+period*shift;
            if (first <= limit) total += 1+(limit-first)/(period*mod);
            power = power*2%mod;
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000000000LL) << '\n';
}
