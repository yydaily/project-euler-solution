#include <iostream>
#include <numeric>

int main() {
    constexpr int phi = (1009 - 1) * (3643 - 1);
    long long total = 0;
    // For these primes the minimum requires e = 3 (mod 4).
    for (int e = 3; e < phi; e += 4) {
        if (std::gcd(e, phi) == 1 && std::gcd(e - 1, phi) == 2) total += e;
    }
    std::cout << total << '\n';
}
