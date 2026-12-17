#include <iostream>
#include <vector>

long long powerOfTen(int exponent, int modulus) {
    long long result = 1, base = 10;
    while (exponent > 0) {
        if (exponent % 2)
            result = result * base % modulus;
        base = base * base % modulus;
        exponent /= 2;
    }
    return result;
}

int main() {
    constexpr int limit = 200000;
    std::vector<bool> composite(limit);
    for (int p = 2; p * p < limit; ++p)
        if (!composite[p])
            for (int n = p * p; n < limit; n += p)
                composite[n] = true;

    int total = 0, count = 0;
    for (int p = 2; p < limit; ++p) {
        // p divides R(k) exactly when 9p divides 10^k - 1.
        if (composite[p] || powerOfTen(1000000000, 9 * p) != 1)
            continue;
        total += p;
        if (++count == 40) {
            std::cout << total << '\n';
            return 0;
        }
    }
    return 1;
}
