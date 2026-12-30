#include <iostream>
#include <vector>
#include <algorithm>
#include <iomanip>

const unsigned long long BLOCK = 1ULL << 17, MASK = (1ULL << 48) - 1;

unsigned long long digits(unsigned long long n) {
    unsigned long long twos = 0, blocks = 0;
    std::vector<unsigned long long> queries;
    while (n > 0) {
        blocks += n/BLOCK;
        queries.push_back(n);
        n /= 2;
        twos += n;
    }
    std::sort(queries.begin(), queries.end(), [](unsigned long long a, unsigned long long b) { return a%BLOCK < b%BLOCK; });

    unsigned long long product = 1, linear = 0, quadratic = 0, odd = 1;
    unsigned long long result = 1L << (twos%4);
    for (unsigned long long x : queries) {
        unsigned long long r = x%BLOCK, q = x/BLOCK;
        while (odd <= r) {
            // Low three coefficients of the product of (odd + q*BLOCK).
            quadratic = (quadratic*odd + linear*BLOCK) & MASK;
            linear = (linear*odd + product*BLOCK) & MASK;
            product = product*odd & MASK;
            odd += 2;
        }
        result = result*(product + q*(linear + q*quadratic)) & MASK;
    }
    for (; odd < BLOCK; odd += 2) product = product*odd & MASK;
    while (blocks > 0) {
        if ((blocks & 1) != 0) result = result*product & MASK;
        product = product*product & MASK;
        blocks >>= 1;
    }
    return result;
}

int main() {
    unsigned long long n = 1;
    for (int i = 2; i <= 20; ++i) n *= i;
    std::cout << std::uppercase << std::hex << std::setw(12)
              << std::setfill('0') << digits(n) << '\n';
}
