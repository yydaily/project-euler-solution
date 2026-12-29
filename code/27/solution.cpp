#include <iostream>
#include <vector>
using namespace std;

constexpr int limit = 1000;
constexpr int bound = 3 * limit + 2;  // Upper bound for f(2).
const vector<bool> smallPrime = [] {
    vector<bool> prime(bound + 1, true);
    prime[0] = prime[1] = false;
    for (int p = 2; p * p <= bound; ++p)
        if (prime[p])
            for (int m = p * p; m <= bound; m += p)
                prime[m] = false;
    return prime;
}();

bool isPrime(int value) {
    if (value < 2)
        return false;
    if (value <= bound)
        return smallPrime[value];
    if (value % 2 == 0)
        return false;
    for (int d = 3; d * d <= value; d += 2)
        if (value % d == 0)
            return false;
    return true;
}

int main() {
    // The first two values are b and 1 + a + b, both at most 2 * limit.
    vector<int> primes;
    for (int value = 2; value <= 2 * limit; ++value)
        if (isPrime(value))
            primes.push_back(value);

    int longest = 0, product = 0;
    for (int b : primes) {
        if (b > limit)
            break;
        for (int second : primes) {
            int a = second - b - 1;
            if (a >= limit)
                break;

            int n = 2; // Both f(0) and f(1) are prime.
            while (isPrime(n * n + a * n + b))
                ++n;
            if (n > longest) {
                longest = n;
                product = a * b;
            }
        }
    }
    cout << product << '\n';
    return 0;
}
