#include <iostream>
#include <numeric>

using Int = long long;
constexpr Int limit = 1'000'000'000'000'000'000LL;

Int search(Int n, Int sigma, Int target, Int minimum) {
    // The remaining coprime factor must have quotient target*n/(2*sigma).
    Int numerator = target * (n / 2);
    if (numerator <= sigma) return numerator == sigma ? n : 0;
    Int den = sigma / std::gcd(numerator, sigma);
    if (den > limit / n || std::gcd(den, n) != 1) return 0;

    auto add_prime = [&](Int p, Int lower) {
        if (p < minimum || n % p == 0) return 0LL;
        Int total = 0, power = 1, divisor_sum = 1;
        while (power <= limit / n / p) {
            power *= p;
            divisor_sum += power;
            total += search(n * power, sigma * divisor_sum, target, lower);
        }
        return total;
    };

    if (den > 1) {
        Int p = 3;
        while (p * p <= den && den % p != 0) p += 2;
        return add_prime(p * p <= den ? p : den, minimum);
    }
    // An integer quotient >= 2 requires a prime below 29.
    Int total = 0;
    for (int p : {3, 5, 7, 11, 13, 17, 19, 23}) total += add_prime(p, p + 1);
    return total;
}

int main() {
    Int total = 0;
    for (int t = 3; t <= 13; t += 2) {
        for (Int n = 2; n <= limit; n *= 2) total += search(n, 2 * n - 1, t, 3);
    }
    std::cout << total << '\n';
}
