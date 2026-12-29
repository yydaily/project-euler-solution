#include <iostream>
#include <vector>

std::vector<int> primes_up_to(int limit) {
    std::vector<bool> composite(limit + 1);
    std::vector<int> primes;
    for (int p = 2; p <= limit; ++p) {
        if (composite[p])
            continue;
        primes.push_back(p);
        if (p <= limit / p)
            for (int i = p * p; i <= limit; i += p)
                composite[i] = true;
    }
    return primes;
}

const auto primes = primes_up_to(100000);

bool is_prime(long long n) {
    if (n < 2)
        return false;
    for (int p : primes) {
        if (1LL * p * p > n)
            break;
        if (n % p == 0)
            return false;
    }
    return true;
}

// Fill the remaining places with exactly 'changes' digits different from d.
long long search(int d, int left, int changes, long long prefix) {
    if (left == 0)
        return is_prime(prefix) ? prefix : 0;

    int reserved = left > 1 && (d % 2 == 0 || d == 5) ? 1 : 0;
    long long sum = 0;
    for (int digit = prefix == 0 ? 1 : 0; digit <= 9; ++digit) {
        if (left == 1 && (digit % 2 == 0 || digit == 5))
            continue;
        int remaining = changes - (digit != d);
        if (remaining >= reserved && remaining < left)
            sum += search(d, left - 1, remaining, 10 * prefix + digit);
    }
    return sum;
}

int main() {
    constexpr int length = 10;
    long long total = 0;
    for (int d = 0; d <= 9; ++d) {
        for (int changes = 0; changes <= length; ++changes) {
            long long sum = search(d, length, changes, 0);
            if (sum) {
                total += sum;
                break;
            }
        }
    }
    std::cout << total << '\n';
}
