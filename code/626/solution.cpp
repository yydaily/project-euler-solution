#include <iostream>
#include <vector>

const int MOD = 1001001011;

long long power(long long a, int e) {
    long long result = 1;
    for (; e > 0; e /= 2) {
        if (e%2 == 1) result = result*a % MOD;
        a = a*a % MOD;
    }
    return result;
}

int gcd(int a, int b) {
    return b == 0 ? a : gcd(b, a%b);
}

struct Type {
    std::vector<int> parts;
    int low = 0;
    long long weight = 0;
};

using Types = std::vector<Type>;
void generate(int n, int start, int copies, long long z, Type& t, Types& out) {
    if (n == 0) {
        t.weight = power(z, MOD-2);
        t.low = 32;
        for (int x : t.parts) if ((x & -x) < t.low) t.low = x & -x;
        out.push_back(t);
        return;
    }
    for (int x = start; x <= n; ++x) {
        int mult = x == start ? copies+1 : 1;
        Type next = t;
        next.parts.push_back(x);

        generate(n-x, x, mult, z*(2*x*mult)%MOD, next, out);
    }
}

long long solve(int n) {
    Types types;
    Type empty{};

    generate(n, 1, 0, 1, empty, types);
    std::vector<long long> powers(n*n+2*n+1, 1);
    for (int i = 1; i < (int)powers.size(); i++) powers[i] = 2*powers[i-1]%MOD;
    long long total = 0;
    for (int i = 0; i < (int)types.size(); i++) {
        const Type& a = types[i];
        std::vector<int> cells(n+1);
        for (int y = 1; y <= n; y++)
            for (int x : a.parts) cells[y] += gcd(x, y);

        // Swapping row and column types preserves the contribution.
        for (int j = 0; j <= i; j++) {
            const Type& b = types[j];
            int exponent = a.low == b.low ? 1 : 0;
            for (int x : a.parts) if ((x & -x) < b.low) ++exponent;
            for (int y : b.parts) {
                exponent += cells[y];
                if ((y & -y) < a.low) ++exponent;
            }
            long long term = a.weight*b.weight%MOD * powers[exponent]%MOD;
            total += i == j ? term : 2*term;
        }
    }
    return total%MOD;
}

int main() {
    std::cout << solve(20) << '\n';
}
