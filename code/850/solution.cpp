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

Int difference(Int n, int start, int k, int end, const std::vector<int>& primes) {
    // h_k and h_end agree until a prime exponent exceeds k.
    Int total = 0;
    for (int i = start; i < (int)primes.size(); ++i) {
        Int p = primes[i], test = n;
        for (int j = 0; j <= k; ++j) {
            test /= p;
            if (test == 0) return total;
        }
        Int q = n/(p*p), common = 1, local = 1;
        for (int e = 2; q > 0; ++e, q /= p) {
            Int high = common*(p-1)%mod;
            common = common*p%mod;
            if (e <= k) {
                local = common;
                if (q >= p*p)
                    total += high*difference(q, i+1, k, end, primes)%mod;
            } else {
                Int full = q < p*p ? q : weighted(q, i+1, end, primes);
                total -= high*(full%mod)%mod;
                if ((e-1)%k != 0) {
                    Int low = local*(p-1)%mod;
                    local = local*p%mod;
                    Int sub = q < p*p ? q : weighted(q, i+1, k, primes);
                    total += low*(sub%mod)%mod;
                }
            }
            total %= mod;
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
    doubled = (doubled-n)%mod;
    if (count > 1) {
        doubled = (doubled-(count-1)%mod*weighted(n,0,end,primes))%mod;
        for (int k = 3; k < end; k += 2)
            doubled = (doubled-difference(n,0,k,end,primes))%mod;
    }
    return (doubled+mod)%mod/2;
}

int main() {
    std::cout << solve(33557799775533) << '\n';
}
