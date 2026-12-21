#include <iostream>
#include <cmath>
#include <vector>
using Int = long long;
constexpr Int mod = 2LL*977676779;

Int weighted(Int n, int start, int k, const std::vector<int>& primes) {
    Int total = n%mod;
    for (int i = start; i < (int)primes.size(); ++i) {
        Int p = primes[i];
        if (p*p > n) break;
        Int q = n/(p*p), prev = 1;
        for (int e = 2; q > 0; ++e, q /= p) {
            if ((e-1)%k == 0) continue;
            Int h = prev*(p-1)%mod;
            prev = prev*p%mod;
            Int sub = q < p*p ? q : weighted(q,i+1,k,primes);
            total = (total+h*(sub%mod))%mod;
        }
    }
    return total;
}

Int solve(Int n) {
    int limit = (int)std::sqrt(n);
    std::vector<bool> composite(limit+1);
    std::vector<int> primes;
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= limit/p)
            for (int j = p*p; j <= limit; j += p) composite[j] = true;
    }
    int end = 0;
    for (Int v = n; v > 1; v /= 2) ++end;
    end |= 1;
    Int count = (n+1)/2;
    Int triangle = n%2 == 1 ? n%mod*((n+1)/2%mod)%mod : n/2%mod*((n+1)%mod)%mod;
    Int doubled = count%mod*triangle%mod;
    for (int k = 1; k <= end; k += 2) {
        Int copies = k < end ? 1 : count-k/2;
        doubled = (doubled-copies%mod*weighted(n,0,k,primes))%mod;
    }
    return (doubled+mod)%mod/2;
}

int main() {
    std::cout << solve(33557799775533) << '\n';
}
