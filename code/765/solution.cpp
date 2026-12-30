#include <array>
#include <iostream>
#include <iomanip>

// Base 10^6, 780 decimal digits. The largest value is below 10^711.
struct Number {
    static constexpr int base = 1000000;
    std::array<int,130> a{};

    void multiply(int k) {
        long long carry = 0;
        for (int &x : a) {
            carry += 1LL*x*k;
            x = carry % base;
            carry /= base;
        }
    }

    void divide(int k) {
        long long r = 0;
        for (int i = (int)a.size()-1; i >= 0; --i) {
            r = r*base + a[i];
            a[i] = r/k;
            r %= k;
        }
    }

    bool operator<(const Number &b) const {
        for (int i = (int)a.size()-1; i >= 0; --i)
            if (a[i] != b.a[i]) return a[i] < b.a[i];
        return false;
    }

    void add(const Number &b, int sign = 1) {
        int carry = 0;
        for (int i = 0; i < (int)a.size(); ++i) {
            int v = a[i] + sign*b.a[i] + carry;
            carry = (v >= base) - (v < 0);
            a[i] = v - carry*base;
        }
    }
};

int main() {
    Number budget, ways, sum;
    budget.a[0] = ways.a[0] = 1;
    for (int i = 0; i < 1000; ++i) budget.multiply(2);
    budget.divide(Number::base);
    budget.divide(Number::base);

    for (int j = 0; j <= 1000; ++j) {
        // Both budget and ways include the factor 2^j.
        sum.multiply(3);
        if (!(ways < budget)) {
            sum.add(budget);
            for (int i = j; i < 1000; ++i) sum.multiply(3);
            break;
        }
        sum.add(ways);
        budget.add(ways, -1);
        budget.multiply(2);
        ways.multiply(2*(1000-j));
        ways.divide(j+1);
    }
    // floor(2 * 10^10 * sum / 5^1000), then round.
    sum.multiply(200000);
    sum.multiply(100000);
    for (int i = 0; i < 1000; ++i) sum.divide(5);
    long long twice = 1LL*sum.a[1]*Number::base + sum.a[0];
    std::cout << "0." << std::setw(10) << std::setfill('0') << (twice+1)/2 << '\n';
}
