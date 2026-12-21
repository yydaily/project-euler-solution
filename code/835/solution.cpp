#include <iostream>
#include <cmath>
using Int = long long;
constexpr Int mod = 1234567891;

// A pair represents x + y*sqrt(2).
struct Pair { Int x, y; };

Pair mul(Pair a, Pair b) {
    return {(a.x*b.x + 2*a.y*b.y)%mod, (a.x*b.y + a.y*b.x)%mod};
}

Pair power(Pair a, Int e) {
    Pair result{1, 0};
    for (; e; e /= 2) {
        if (e%2) result = mul(result, a);
        a = mul(a, a);
    }
    return result;
}

Int solve(Int digits) {
    const Int inv2 = (mod+1)/2, inv3 = (2*mod+1)/3;
    Int m = (power({10,0}, digits/2).x*inv2 + mod-1)%mod;
    Int first = (4*m*m%mod + 15*m + 17)%mod*m%mod*inv3%mod;

    double root = std::sqrt(2.0);
    Int j = (digits*std::log(10.0)-std::log((4+3*root)/4))/std::log(3+2*root);
    auto [x,y] = power({1,1}, 2*j+1);
    Int second = (2*x + 3*y + mod-5)%mod*inv2%mod;
    return (first + second + mod-12)%mod;
}

int main() {
    std::cout << solve(10000000000) << '\n';
}
