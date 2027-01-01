#include <iostream>
#include <vector>
std::vector<int> primes;
std::vector<std::vector<std::vector<int>>> offsets;

long long visit(long long first, long long step, long long count, int i) {
    int p = primes.at(i);
    long long total = count*p;
    for (int offset : offsets[i][first%p]) {
        if (offset >= count) break;
        long long x = first + step*offset;
        if (count < p) {
            // At most one survivor at each offset.
            int j = i+1;
            while (x % primes.at(j) % 7 == 0) ++j;
            total += primes[j]-p;
        } else {
            long long size = (count-1-offset)/p + 1;
            total += visit(x, step*p, size, i+1) - p*size;
        }
    }
    return total;
}

long long solve(long long limit) {
    primes.clear();
    offsets.clear();
    long long bound = limit;
    for (int p = 2; p <= 200; ++p) {
        bool prime = true;
        int step = 1;
        for (int q : primes) {
            if (p%q == 0) prime = false;
            step = step*q % p;
        }
        if (!prime) continue;
        primes.push_back(p);
        if (bound < 0) continue;
        offsets.emplace_back(p);
        for (int a = 0; a < p; ++a)
            for (int j = 0; j < p; ++j)
                if ((a+j*step)%p%7 == 0) offsets.back()[a].push_back(j);
        if (bound < p) bound = -1;
        else bound = (bound+p-1)/p;
    }
    return visit(1, 1, limit, 0);
}

int main() {
    std::cout << solve(100000000000000000) << '\n';
}
