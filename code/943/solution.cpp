#include <algorithm>
#include <iostream>
#include <vector>
struct Block {
    long long length, sum, state;
};

std::vector<Block> cache;
long long state, leftCount, total;

void emit(int a, int b, int depth, int symbol) {
    if (depth == 0) {
        --leftCount;
        total += symbol == 0 ? a : b;
        return;
    }
    long long flag = 1LL << (depth-1);
    long long mask = 2*flag-1;
    long long key = 4*flag + 2*(state & mask) + symbol;
    if (key < (long long)cache.size() && cache[key].length > 0 &&
        cache[key].length <= leftCount) {
        leftCount -= cache[key].length;
        total += cache[key].sum;
        state = (state & ~mask) | cache[key].state;
        return;
    }

    long long before = leftCount, old = total;
    int child = (state & flag) == 0 ? 0 : 1;
    int count = symbol == 0 ? a : b;
    long long start = state;
    for (int done = 1; done <= count; ++done) {
        emit(a, b, depth-1, child);
        if (leftCount == 0) return;
        if (state == start && done < count) {
            long long length = before-leftCount;
            long long copies = std::min<long long>(count/done, before/length);
            done *= (int)copies;
            leftCount = before-length*copies;
            total = old+(total-old)*copies;
            if (leftCount == 0) return;
        }
    }
    state ^= flag;
    if (key < (long long)cache.size())
        cache[key] = {before-leftCount, total-old, state & mask};
}

long long prefix(int a, int b, long long n) {
    int depth = 0, cap = 0;
    while ((1LL << depth) < n) ++depth;
    for (long long x = n; x >= a+b; x /= a+b) ++cap;
    cache.assign(4 << cap, Block{});
    state = total = 0;
    leftCount = n;
    emit(a, b, depth, 0);
    return total;
}

long long solve(int limit, long long n) {
    long long answer = 0;
    for (int a = 2; a <= limit; ++a)
        for (int b = 2; b <= limit; ++b)
            if (a != b) answer = (answer + prefix(a, b, n)) % 2233222333LL;
    return answer;
}

int main() {
    std::cout << solve(223, 22332223332233) << '\n';
}
