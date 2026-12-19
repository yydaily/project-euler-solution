#include <algorithm>
#include <array>
#include <iostream>
#include <stdexcept>
#include <vector>

constexpr long long MOD = 1000000007;
constexpr long long BASE = 1000000000;

struct Divisor {
    // Each half of 70! fits in 54 decimal digits, most significant first.
    std::array<int, 6> digits{0,0,0,0,0,1};
    int weight = 1;

    Divisor times(int p) const {
        Divisor result;
        long long carry = 0;
        for (int i = 5; i >= 0; --i) {
            carry += (long long)digits[i]*p;
            result.digits[i] = carry%BASE;
            carry /= BASE;
        }
        if (carry) throw std::overflow_error("half too large");
        result.weight = -(long long)weight*p%MOD;
        return result;
    }

    bool operator<(const Divisor& b) const { return digits < b.digits; }
};

// Compare a*b with a power of ten without rounding at either boundary.
bool within(const Divisor& a, const Divisor& b, int exponent, bool inclusive) {
    long long product[12]{};
    for (int i = 0; i < 6; ++i)
        for (int j = 0; j < 6; ++j)
            product[i+j+1] += (long long)a.digits[i]*b.digits[j];
    for (int i = 11; i > 0; --i) {
        product[i-1] += product[i]/BASE;
        product[i] %= BASE;
    }
    int leading = 1;
    for (int i = 0; i < exponent%9; ++i) leading *= 10;
    for (int i = 0; i < 12; ++i) {
        int limit = i == 11-exponent/9 ? leading : 0;
        if (product[i] != limit) return product[i] < limit;
    }
    return inclusive;
}

long long prefix(const std::vector<Divisor>& a, const std::vector<Divisor>& b,
                 int exponent, bool inclusive) {
    size_t j = 0;
    long long total = 0, subtotal = 0;
    for (auto it = a.rbegin(); it != a.rend(); ++it) {
        while (j < b.size() && within(*it, b[j], exponent, inclusive))
            subtotal = (subtotal+b[j++].weight)%MOD;
        total = (total+it->weight*subtotal)%MOD;
    }
    return total;
}

int main() {
    std::vector<Divisor> a(1), b(1);
    for (int p = 2; p <= 70; ++p) {
        bool prime = true;
        for (int d = 2; d*d <= p; ++d) if (p%d == 0) prime = false;
        if (!prime) continue;
        int e = 0;
        for (int q = 70/p; q; q /= p) e += q;
        if (a.size() > b.size()) a.swap(b);
        size_t size = a.size();
        a.reserve(size*(e+1));
        for (size_t i = 0; i < size*e; ++i) a.push_back(a[i].times(p));
    }
    std::sort(a.begin(), a.end());
    std::sort(b.begin(), b.end());
    long long result = prefix(a, b, 60, true)-prefix(a, b, 20, false);
    std::cout << (result%MOD+MOD)%MOD << '\n';
}
