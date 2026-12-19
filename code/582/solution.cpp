#include <array>
#include <cmath>
#include <iostream>

// Six base-10^17 limbs, most significant first.
using Number = std::array<long long, 6>;

Number combine(const Number& x, const Number& y, int a, int b) {
    constexpr long long base = 100000000000000000LL;
    Number result{};
    long long carry = 0;
    for (int i = 5; i >= 0; --i) {
        long long value = a*x[i] + b*y[i] + carry;
        result[i] = value%base;
        carry = value/base;
    }
    return result;
}

int main() {
    const Number limit{2000000000000000LL};  // 2 * 10^100
    int total = 0;
    for (int d = 1; d <= 100; ++d) {
        for (int seed = 1; seed <= d; ++seed) {
            int square = d*d + 3*seed*seed;
            int root = (int)std::sqrt(square);
            if (root*root != square) continue;
            Number x{}, y{};
            x.back() = root;
            y.back() = seed;
            while (true) {
                Number next = combine(x, y, 2, 3);
                if (next > limit) break;
                y = combine(x, y, 1, 2);
                x = next;
                if (x.back()%2 == 0) ++total;
            }
        }
    }
    std::cout << total << '\n';
}
