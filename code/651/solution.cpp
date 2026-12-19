#include <iostream>
#include <vector>

const int MOD = 1000000007;

long long power(long long a, long long e) {
    long long result = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) result = result*a%MOD;
        a = a*a%MOD;
    }
    return result;
}

int phi(int x) {
    int result = x;
    for (int p = 2; p*p <= x; ++p) {
        if (x%p != 0) continue;
        result -= result/p;
        while (x%p == 0) x /= p;
    }
    return x == 1 ? result : result-result/x;
}

int gcd(int a, int b) {
    return b == 0 ? a : gcd(b, a%b);
}

// One family of cycles of a common length plus optional fixed points.
struct Type {
    int weight, length, cycles, fixed;
    Type(int w, int l, int c, int f) {
        weight = w;
        length = l;
        cycles = c;
        fixed = f;
    }
};

std::vector<Type> types(int n) {
    std::vector<Type> out;
    for (int d = 1; d*d <= n; ++d) {
        if (n%d != 0) continue;
        out.emplace_back(phi(d), d, n/d, 0);
        if (d*d != n)
            out.emplace_back(phi(n/d), n/d, d, 0);
    }
    if (n%2 == 1) {
        out.emplace_back(n, 2, n/2, 1);
    } else {
        out.emplace_back(n/2, 2, n/2-1, 2);
        out.emplace_back(n/2, 2, n/2, 0);
    }
    return out;
}

long long patterns(int m, int a, int b) {
    auto right = types(b);
    long long total = 0;
    for (Type x : types(a)) {
        for (Type y : right) {
            long long cycles = (long long)x.cycles*y.cycles*gcd(x.length, y.length)
                        + (long long)x.fixed*(y.cycles+y.fixed) + (long long)y.fixed*x.cycles;
            long long onto = 0, choose = 1;
            for (int j = 1; j <= m; ++j) {
                choose = choose*(m-j+1)/j;
                long long term = choose%MOD*power(j, cycles)%MOD;
                onto += (m-j)%2 == 0 ? term : -term;
            }
            total = (total+(long long)x.weight*y.weight%MOD*(onto%MOD))%MOD;
        }
    }
    long long order = (long long)4*a*b%MOD;
    return (total+MOD)*power(order, MOD-2)%MOD;
}

long long solve() {
    int a = 2, b = 3;
    long long total = 0;
    for (int i = 4; i <= 40; ++i) {
        total += patterns(i, a, b);
        int next = a+b;
        a = b;
        b = next;
    }
    return total%MOD;
}

int main() {
    std::cout << solve() << '\n';
}
