#include <iostream>
#include <vector>
long long solve(int q) {
    const long long mod = 1000000007;
    std::vector<unsigned char> square(q);
    for (long long i = 1; i <= q/2; ++i) square[i*i%q] = 1;

    // For q = 1 (mod 4), the wrapped bit and the constant carry to bit 1.
    int complement = square[q-2];
    long long value = 0;
    for (int i = q-1; i >= 0; --i) {
        int bit = i < 2 ? i : square[i-1];
        value = (2*value + (bit ^ complement)) % mod;
    }
    return value;
}

int main() {
    std::cout << solve(74207281) << '\n';
}
