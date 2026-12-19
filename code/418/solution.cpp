#include <algorithm>
#include <iostream>
#include <vector>

using Int = long long;
using Wide = __int128;
constexpr Int cap = 1000000000000000000LL;

// Split 43! at 31! so both partial products and the scaled remainder fit.
Wide quotient(Int d) {
    Wide left = 1, right = 1;
    for (int i = 2; i <= 31; ++i) left *= i;
    for (int i = 32; i <= 43; ++i) right *= i;
    return (left / d) * right + (left % d) * right / d;
}

std::vector<Int> divisors(int lo, int hi) {
    std::vector<Int> values{1};
    for (int p = lo; p <= hi; ++p) {
        bool prime = true;
        for (int j = 2; j * j <= p; ++j) if (p % j == 0) prime = false;
        if (!prime) continue;
        int e = 0;
        for (int n = 43 / p; n > 0; n /= p) e += n;
        int size = values.size();
        for (int i = 0; i < size; ++i) {
            Int v = values[i];
            for (int j = 0; j < e && v <= cap / p; ++j) values.push_back(v *= p);
        }
    }
    std::sort(values.begin(), values.end());
    return values;
}

int main() {
    auto left = divisors(2, 7), right = divisors(8, 43);
    Int root = 1, upper = cap;
    while (upper - root > 1) {
        Int mid = (root + upper) / 2;
        if (Wide(mid) * mid <= quotient(mid)) root = mid;
        else upper = mid;
    }
    for (Int width = root / 100000; width < root; width *= 2) {
        Int low = root - width, high = root + width;
        std::vector<Int> near;
        for (Int x : left) {
            auto it = std::lower_bound(right.begin(), right.end(), (low + x - 1) / x);
            for (; it != right.end() && *it <= high / x; ++it) near.push_back(x * *it);
        }
        std::sort(near.begin(), near.end());
        Int a = 0, b = 0, c = 0;
        for (auto i = near.begin(); i != near.end() && *i <= root; ++i) {
            Wide product = quotient(*i);
            for (auto j = i; j != near.end() && Wide(*j) * *j <= product; ++j) {
                if (product % *j != 0 || product / *j > high) continue;
                Int last = product / *j;
                if (!a || Wide(last) * a < Wide(c) * *i) {
                    a = *i;
                    b = *j;
                    c = last;
                }
            }
        }
        if (a && Wide(low) * c <= Wide(root) * a && Wide(high) * a >= Wide(root + 1) * c) {
            std::cout << a + b + c << '\n';
            return 0;
        }
    }
    return 1;
}
