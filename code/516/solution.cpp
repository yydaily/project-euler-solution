#include <iostream>
#include <vector>
#include <algorithm>

std::vector<long long> smooth = {};
std::vector<long long> primes;
std::vector<long long> prefix;

bool prime(long long n) {
    if (n%2 == 0) return false;
    for (long long d = 3; d*d <= n; d += 2)
        if (n%d == 0) return false;
    return true;
}

long long visit(long long base, int start, long long limit) {
    long long bound = limit/base;
    int lo = 0, hi = (int)smooth.size();
    while (lo < hi) {
        int mid = (lo+hi)/2;
        if (smooth[mid] <= bound) lo = mid+1;
        else hi = mid;
    }
    long long total = base * prefix[lo];
    for (int i = start; i < (int)primes.size(); ++i) {
        long long p = primes[i];
        if (p > bound) break;
        total += visit(base*p, i+1, limit);
    }
    return total & 0xffffffffL;
}

long long solve(long long limit) {
    smooth.clear();
    primes.clear();
    smooth.push_back(1);
    for (int p : {2, 3, 5}) {
        for (int i = 0; i < (int)smooth.size(); ++i) {
            long long next = p * smooth[i];
            if (next <= limit) smooth.push_back(next);
        }
    }
    std::sort(smooth.begin(), smooth.end());
    prefix.resize(smooth.size()+1);
    int i = 0;
    for (long long h : smooth) {
        prefix[i+1] = prefix[i]+h;
        ++i;
        if (h >= 5 && h < limit && prime(h+1)) primes.push_back(h+1);
    }
    return visit(1, 0, limit);
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
