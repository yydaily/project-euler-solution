#include <algorithm>
#include <array>
#include <iostream>
#include <stdexcept>
#include <vector>
#include <queue>
#include <cstdlib>

constexpr long long MOD = 1000000007;
constexpr long long BASE = 1000000000;

struct Divisor {
    // Each half of 70! fits in 54 decimal digits, most significant first.
    std::array<int, 6> digits{0,0,0,0,0,1};
    int weight = 1;

    Divisor scaled(int factor) const {
        int p = std::abs(factor);
        Divisor result;
        long long carry = 0;
        for (int i = 5; i >= 0; --i) {
            carry += (long long)digits[i]*p;
            result.digits[i] = carry%BASE;
            carry /= BASE;
        }
        if (carry) throw std::overflow_error("half too large");
        result.weight = (long long)weight*factor%MOD;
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

struct Group {
    std::vector<Divisor> values{Divisor{}};
    std::vector<int> factors{1};
    size_t size() const { return values.size()*factors.size(); }

    void extend(int p, int e) {
        if (p >= 37) {
            size_t size = factors.size();
            for (size_t i = 0; i < size*e; i++) factors.push_back(-p*factors[i]);
        } else {
            size_t size = values.size();
            values.reserve(size*(e+1));
            for (size_t i = 0; i < size*e; i++) values.push_back(values[i].scaled(-p));
        }
    }
};

// For each fixed factor, scaling preserves the order of the smaller divisors.
struct Stream {
    struct Cursor { Divisor current; int factor, index; };
    struct Compare {
        bool reverse;
        bool operator()(const Cursor& x, const Cursor& y) const {
            return reverse ? x.current < y.current : y.current < x.current;
        }
    };
    const std::vector<Divisor>& values;
    int step;
    std::priority_queue<Cursor, std::vector<Cursor>, Compare> queue;

    Stream(const Group& group, bool reverse)
        : values(group.values), step(reverse ? -1 : 1), queue(Compare{reverse}) {
        int pos = reverse ? (int)values.size()-1 : 0;
        for (int f : group.factors) queue.push({values[pos].scaled(f), f, pos});
    }

    Divisor pop() {
        auto row = queue.top();
        queue.pop();
        int i = row.index+step;
        if (i >= 0 && i < (int)values.size())
            queue.push({values[i].scaled(row.factor), row.factor, i});
        return row.current;
    }
};

int main() {
    Group a, b;
    for (int p = 2; p <= 70; ++p) {
        bool prime = true;
        for (int d = 2; d*d <= p; ++d) if (p%d == 0) prime = false;
        if (!prime) continue;
        int e = 0;
        for (int q = 70/p; q; q /= p) e += q;
        if (a.size() > b.size()) std::swap(a,b);
        a.extend(p,e);
    }
    std::sort(a.values.begin(), a.values.end());
    std::sort(b.values.begin(), b.values.end());
    Stream left(a, true), upper(b, false), lower(b, false);
    long long result = 0, subtotal = 0;
    while (!left.queue.empty()) {
        auto x = left.pop();
        while (!upper.queue.empty() && within(x, upper.queue.top().current, 60, true))
            subtotal = (subtotal+upper.pop().weight)%MOD;
        while (!lower.queue.empty() && within(x, lower.queue.top().current, 20, false))
            subtotal = (subtotal-lower.pop().weight)%MOD;
        result = (result+x.weight*subtotal)%MOD;
    }
    std::cout << (result%MOD+MOD)%MOD << '\n';
}
