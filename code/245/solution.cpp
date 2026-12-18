#include <cmath>
#include <iostream>
#include <numeric>
#include <vector>

using Int = long long;
constexpr Int limit = 200'000'000'000LL;
std::vector<Int> primes;

// Candidates are odd, greater than 2, and at most limit.
bool is_prime(Int q) {
    for (Int p : primes) {
        if (p * p > q) break;
        if (q % p == 0) return false;
    }
    return true;
}

Int semiprimes() {
    Int total = 0;
    for (Int p : primes) {
        // For n = p*q, p + q - 1 divides p^2 - p + 1.
        Int value = p * p - p + 1, rest = value;
        std::vector<Int> divisors{1};
        for (Int r : primes) {
            if (r * r > rest) break;
            if (rest % r != 0) continue;
            auto count = divisors.size();
            Int power = 1;
            do {
                rest /= r;
                power *= r;
                for (size_t i = 0; i < count; ++i) divisors.push_back(divisors[i] * power);
            } while (rest % r == 0);
        }
        if (rest > 1) {
            auto count = divisors.size();
            for (size_t i = 0; i < count; ++i) divisors.push_back(divisors[i] * rest);
        }
        for (Int d : divisors) {
            Int q = value / d - p + 1;
            if (q > p && q <= limit / p && is_prime(q)) total += p * q;
        }
    }
    return total;
}

Int extend(Int m, Int phi, size_t start) {
    Int total = 0;
    for (size_t j = start; j < primes.size(); ++j) {
        Int p = primes[j], a = m * p, high = limit / a;
        if (high <= p) break;
        if (std::gcd(m, p - 1) != 1) continue;
        Int b = phi * (p - 1), diff = a - b;
        // k = (a*q - 1)/(diff*q + b) increases with the last prime q.
        Int low_k = (a * p - 1) / (diff * p + b);
        Int high_k = (a * high - 1) / (diff * high + b);
        for (Int k = 2 * (low_k / 2 + 1); k <= high_k; k += 2) {
            Int den = a - k * diff, num = k * b + 1;
            if (num % den == 0 && is_prime(num / den)) total += a * (num / den);
        }
        if (p * p < high) total += extend(a, b, j + 1);
    }
    return total;
}

int main() {
    int bound = std::sqrt(limit);
    std::vector<bool> composite(bound + 1);
    for (Int p = 3; p <= bound; p += 2) {
        if (composite[p]) continue;
        primes.push_back(p);
        for (Int j = p * p; j <= bound; j += 2 * p) composite[j] = true;
    }
    Int total = semiprimes();
    for (size_t i = 0; i < primes.size(); ++i) {
        Int p = primes[i];
        if (p * p * p > limit) break;
        total += extend(p, p - 1, i + 1);
    }
    std::cout << total << '\n';
}
