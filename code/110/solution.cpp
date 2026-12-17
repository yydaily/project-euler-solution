#include <iostream>
#include <iterator>
#include <limits>

constexpr long long limit = 4000000;
// 3^15 exceeds twice the required number of solutions.
constexpr int primes[] = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47};
long long best = 1;

void search(std::size_t index, int max_exp, long long n, long long divisors) {
    if (divisors > 2 * limit) {
        best = n;
        return;
    }
    if (index == std::size(primes))
        return;
    int p = primes[index];
    // Each additional prime factor costs at least p and at most triples the count.
    long long budget = (best - 1) / n;
    for (long long possible = divisors; possible <= 2 * limit; possible *= 3) {
        budget /= p;
        if (!budget)
            return;
    }

    for (int e = 1; e <= max_exp; ++e) {
        if (n > (best - 1) / p)
            break;
        n *= p;
        search(index + 1, e, n, divisors * (2 * e + 1));
    }
}

int main() {
    for (int p : primes)
        best *= p;
    search(0, std::numeric_limits<long long>::digits, 1, 1);
    std::cout << best << '\n';
}
