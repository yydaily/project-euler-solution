#include <iostream>
#include <vector>
#include <map>
#include <numeric>
using Int = long long;

Int power(Int a, Int e, Int m) {
    Int value = 1;
    a %= m;
    while (e > 0) {
        if (e % 2 == 1) value = value*a % m;
        a = a*a % m;
        e /= 2;
    }
    return value;
}

Int orderOf(Int a, Int q, Int phi) {
    Int order = phi, x = phi;
    for (Int p = 2; p*p <= x; ++p) {
        if (x % p != 0) continue;
        while (x % p == 0) x /= p;
        while (order % p == 0 && power(a, order/p, q) == 1) order /= p;
    }
    if (x > 1 && power(a, order/x, q) == 1) order /= x;
    return order;
}

struct Cycle {
    Int length, count;
};

Int swaps(Int rows, Int x) {
    std::map<Int,int> powers;
    for (Int part : {x-1, x+1, x*x+1}) {
        for (Int p = 2; p*p <= part; ++p) {
            while (part % p == 0) {
                ++powers[p];
                part /= p;
            }
        }
        if (part > 1) ++powers[part];
    }
    std::vector<Cycle> cycles{{1,1}};
    for (auto [p,e] : powers) {
        Int q = 1;
        int old = cycles.size();
        for (int k = 1; k <= e; ++k) {
            q *= p;
            Int phi = q-q/p, order = orderOf(rows,q,phi);
            for (int i = 0; i < old; ++i) {
                Cycle a = cycles[i];
                Int g = std::gcd(a.length,order);
                cycles.push_back({a.length/g*order, a.count*(phi/order)*g});
            }
        }
    }
    Int result = x*x*x*x-1;
    for (Cycle a : cycles) result -= a.count;
    return result;
}

Int solve() {
    Int sum = 0;
    for (Int n = 2; n <= 100; ++n)
        for (Int m = n; m <= 100; ++m)
            sum += swaps(n*n*n*n,n*m);
    return sum;
}

int main() {
    std::cout << solve() << '\n';
}
