#include <iostream>
#include <queue>
#include <functional>
#include <vector>

constexpr long long MOD = 1234567891;

long long power(long long a, long long e, long long m) {
    long long r = 1;
    while (e > 0) {
        if (e%2 == 1) r = r*a%m;
        a = a*a%m;
        e /= 2;
    }
    return r;
}

long long solve(int n, long long rounds) {
    std::priority_queue<int, std::vector<int>, std::greater<int>> heap;
    for (int i = 2; i <= n; ++i) heap.push(i);
    while (rounds > 0 && heap.top()*heap.top() < n) {
        int v = heap.top();
        heap.pop();
        heap.push(v*v);
        --rounds;
    }
    long long e = power(2, rounds/(n-1), MOD-1);
    int extra = (int)(rounds%(n-1));
    long long sum = 0;
    for (int i = 0; i < n-1; ++i) {
        long long v = power(heap.top(), e, MOD);
        heap.pop();
        sum = (sum + (i < extra ? v*v : v))%MOD;
    }
    return sum;
}

int main() {
    std::cout << solve(10000, 10000000000000000) << '\n';
}
