#include <iostream>

using Int = long long;
constexpr Int mod = 1000000007, inv6 = 166666668;

Int failures(Int capacity, Int n) {
    Int half = capacity/2;
    if (n <= half || capacity <= 2) return 0;
    Int extra = n-half;
    Int m = extra > half/2 ? (extra-half/2)%mod : 0;
    Int center = m*(m-1)%mod*(4*m+1)%mod*inv6%mod;
    return (3*failures(half,extra)+center)%mod;
}

Int triples(Int n) {
    n %= mod;
    return (n+1)*(n+2)%mod*(n+3)%mod*inv6%mod;
}

Int solve(Int n) {
    Int total = 0, k = 1;
    for (Int half = 1; half < n; half *= 2, ++k) {
        Int end = n < 2*half ? n : 2*half;
        Int count = (triples(end)-triples(half)+mod)%mod;
        total = (total + k*count + failures(2*half,end))%mod;
    }
    return total;
}

int main() {
    std::cout << solve(1111111111111111111) << '\n';
}
