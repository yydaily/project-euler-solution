#include <algorithm>
#include <iostream>
#include <vector>

int digit_sum(long long n) {
    int sum = 0;
    while (n) {
        sum += n % 10;
        n /= 10;
    }
    return sum;
}

int main() {
    constexpr long long limit = 999'999'999'999'999'999LL;
    constexpr int rank = 30;
    std::vector<long long> terms;
    for (long long base = 2; base <= 9 * 18; ++base) {
        long long power = base;
        while (power <= limit / base) {
            power *= base;
            if (power >= 10 && digit_sum(power) == base)
                terms.push_back(power);
        }
    }
    // All omitted values exceed the limit, so the first 30 terms are final.
    if (terms.size() < rank)
        return 1;
    std::sort(terms.begin(), terms.end());
    std::cout << terms[rank - 1] << '\n';
}
