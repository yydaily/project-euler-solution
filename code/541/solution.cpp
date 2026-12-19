#include <iostream>
#include <vector>
#include <utility>
#include <stdexcept>

long long inverse(long long a, long long mod) {
    long long b = mod, x = 1, y = 0;
    while (b != 0) {
        long long r = a%b, t = x-a/b*y;
        a = b;
        b = r;
        x = y;
        y = t;
    }
    return x < 0 ? x+mod : x;
}

long long mul(long long a, long long b, long long mod) {
    long long result = 0;
    while (b > 0) {
        if ((b&1) != 0) result = (result+a)%mod;
        a = (a+a)%mod;
        b >>= 1;
    }
    return result;
}

// For p=137 all denominators 1,...,8 are units modulo p^k.
long long solve() {
    const int p = 137, digits = 8;
    long long mod = 1;
    for (int i = 0; i < digits; ++i) mod *= p;
    std::vector<long long> v(digits+1), delta(digits+1);
    for (int i = 0; i < digits; ++i) {
        v[i+1] = v[i];
        for (int j = 1; j < p; j++) v[i+1] = (v[i+1]+inverse(i*p+j, mod))%mod;
    }
    for (int i = 0; i <= digits; ++i) {
        delta[i] = v[0];
        for (int j = 0; j < digits-i; j++) v[j] = (v[j+1]+mod-v[j])%mod;
    }

    std::vector<std::pair<long long,long long>> nodes{{0,0}};
    while (mod > 1) {
        std::vector<std::pair<long long,long long>> children;
        long long last = 0;
        for (auto node : nodes) {
            long long n = node.first, s = node.second/p;
            long long choose = 1;
            for (int i = 1; i <= digits && i <= n; i++) {
                choose = mul(mul(choose, n-i+1, mod), inverse(i, mod), mod);
                s = (s+mul(choose, delta[i], mod))%mod;
            }
            for (int j = 0; j < p; ++j) {
                last = n*p+j;
                if (j > 0) s = (s+inverse(last, mod))%mod;
                if (last > 0 && s%p == 0)
                    children.emplace_back(last, s);
            }
        }
        if (children.empty()) return last;
        nodes = children;
        mod /= p;
    }
    throw std::logic_error("insufficient precision");
}

int main() {
    std::cout << solve() << '\n';
}
