#include <iostream>
#include <vector>
using Int = long long;

Int power(Int a, Int e, Int mod) {
    Int value = 1;
    for (; e > 0; e /= 2) {
        if (e % 2 == 1) value = value*a % mod;
        a = a*a % mod;
    }
    return value;
}

Int residue(Int n, int p) {
    Int mod = p*p*p, phi = p*p*(p-1);
    int count = n < 3*p ? (int)n+1 : 3*p;
    std::vector<Int> diff(count);
    for (int i = 0; i < count; ++i) diff[i] = power(i, n, mod);
    // Keep the unit even when the binomial coefficient is zero modulo p^3.
    Int unit = 1, exponent = 0, total = 0;
    for (int j = 0; j < count; ++j) {
        Int choose = unit*power(p, exponent, mod) % mod;
        total = (total + choose*diff[0] % mod * power(2, n-j, mod)) % mod;
        if (j+1 == count) break;
        for (int i = 0; i < count-j-1; ++i)
            diff[i] = (diff[i+1]-diff[i]+mod) % mod;
        Int a = n-j, b = j+1;
        while (a % p == 0) {
            a /= p;
            ++exponent;
        }
        while (b % p == 0) {
            b /= p;
            --exponent;
        }
        unit = unit*(a % mod) % mod * power(b, phi-1, mod) % mod;
    }
    return total;
}

Int solve(Int n) {
    Int answer = 0, product = 1;
    for (int p : {83, 89, 97}) {
        Int mod = p*p*p, phi = p*p*(p-1);
        Int delta = (residue(n, p) - answer % mod + mod) % mod;
        Int step = delta*power(product % mod, phi-1, mod) % mod;
        answer += product*step;
        product *= mod;
    }
    return answer;
}

int main() {
    std::cout << solve(1000000000000000000) << '\n';
}
