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

long long solve(int k, long long n) {
    std::vector<int> work(k+1);
    std::vector<int> primes, powers;
    work[1] = 1;
    long long exponent = (n+1)%(MOD-1);
    long long total = 0, choose = 1, t = 0;
    for (int j = 0; j < k; ++j) {
        long long value = work[j];
        if (j >= 2) {
            // Future slots contain powers, earlier slots contain inverses.
            if (value == 0) {
                value = power(j, exponent);
                if ((long long)j*j < k) {
                    primes.push_back(j);
                    powers.push_back((int)value);
                }
            }
            for (int i = 0; i < (int)primes.size(); ++i) {
                int p = primes[i];
                if ((long long)p*j >= k) break;
                work[p*j] = (int)(value*powers[i]%MOD);
                if (j%p == 0) break;
            }
            work[j] = MOD-(int)((long long)(MOD/j)*work[MOD%j]%MOD);
        }
        if (j > 0) choose = choose*(k+2-j)%MOD*work[j]%MOD;
        long long words = 1;
        if (j == 1) words = (n+1)%MOD;
        else if (j >= 2) words = (value-1)*work[j-1]%MOD;
        long long signedTerm = (k-j)%2 == 0 ? choose : -choose;
        t = (t+(j == 0 ? 1 : 0)+signedTerm+MOD)*500000004%MOD;
        long long weight = 1-t;
        total += weight*words%MOD;
    }
    return (total%MOD+MOD)%MOD;
}

int main() {
    std::cout << solve(10000000, 1000000000000LL) << '\n';
}
