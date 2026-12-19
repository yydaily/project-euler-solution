#include <iostream>
#include <vector>
#include <algorithm>

const long long MOD = 123454321;
std::vector<int> primes;
std::vector<long long> values;
int count;

void visit(long long x, int start, long long limit) {
    values.push_back(x);
    ++count;
    if (x % 2 != 0) return;
    long long half = x/2, largest = limit/half;
    for (int j = start; j < (int)primes.size(); ++j) {
        int p = primes[j];
        if (p > largest) break;
        visit(half*p, j, limit);
    }
}

long long solve(int factors, int rank) {
    primes.clear();
    std::vector<bool> composite(2*rank+1);
    for (int p = 3; p <= 2*rank; p += 2) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= 2*rank/p)
            for (int i = p*p; i <= 2*rank; i += p+p) composite[i] = true;
    }
    // At most 34 odd factors when rank <= 10^6.
    int shift = factors < 34 ? factors : 34;
    long long unit = 1LL << shift;
    for (int bound = 1; ; bound = bound*2 < rank ? bound*2 : rank) {
        values.clear(); count = 0;
        for (long long x = unit; x <= unit*bound; x *= 2) visit(x, 0, unit*bound);
        if (count < rank) continue;
        std::nth_element(values.begin(), values.begin()+rank-1, values.end());
        long long answer = values[rank-1] % MOD, base = 2;
        for (int e = factors-shift; e > 0; e /= 2) {
            if (e%2 == 1) answer = answer*base % MOD;
            base = base*base % MOD;
        }
        return answer;
    }
}

int main() {
    std::cout << solve(1000000, 1000000) << '\n';
}
