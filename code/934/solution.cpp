#include <iostream>
#include <vector>
std::vector<int> primes, jumps;

long long visit(long long first, long long step, long long count, int i) {
    int p = primes.at(i);
    if (count < p) {
        long long sum = 0;
        for (int k = 0; k < count; ++k) {
            long long x = first + k*step;
            int j = i;
            while (x % primes.at(j) % 7 == 0) ++j;
            sum += primes[j];
        }
        return sum;
    }

    // Only residue classes 0, 7, 14, ... survive to the next prime.
    long long total = count*p;
    for (int r = 0; r < p; r += 7) {
        long long offset = (r + p - first%p) * jumps[i] % p;
        long long size = (count-1-offset)/p + 1;
        total += visit(first+step*offset, step*p, size, i+1) - p*size;
    }
    return total;
}

long long solve(long long limit) {
    primes.clear();
    jumps.clear();
    for (int p = 2; p <= 200; ++p) {
        bool prime = true;
        int step = 1;
        for (int q : primes) {
            if (p%q == 0) prime = false;
            step = step*q % p;
        }
        if (!prime) continue;
        int inv = 1;
        while (step*inv % p != 1) ++inv;
        primes.push_back(p);
        jumps.push_back(inv);
    }
    return visit(1, 1, limit, 0);
}

int main() {
    std::cout << solve(100000000000000000) << '\n';
}
