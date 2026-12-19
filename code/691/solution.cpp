#include <iostream>
#include <vector>
#include <algorithm>

long long solve(int n) {
    int cap = 2*n+1;
    std::vector<int> len(cap), link(cap), occ(cap), zero(cap), one(cap);
    int last = 1, size = 1;
    long long rem = 0;
    for (int i = 0; i < n; ++i) {
        rem += 9227465;
        int bit = __builtin_parity(i);
        if (rem >= 14930352) {
            rem -= 14930352;
            bit ^= 1;
        }
        auto &next = bit == 0 ? zero : one;
        int p = last, cur = ++size;
        len[cur] = len[last]+1;
        occ[cur] = 1;
        while (p != 0 && next[p] == 0) {
            next[p] = cur;
            p = link[p];
        }
        if (p == 0) link[cur] = 1;
        else {
            int q = next[p];
            if (len[p]+1 == len[q]) link[cur] = q;
            else {
                int clone = ++size;
                len[clone] = len[p]+1;
                link[clone] = link[q];
                zero[clone] = zero[q];
                one[clone] = one[q];
                while (p != 0 && next[p] == q) {
                    next[p] = clone;
                    p = link[p];
                }
                link[cur] = link[q] = clone;
            }
        }
        last = cur;
    }
    // Reuse the transitions for child counts and a leaf queue.
    std::fill(zero.begin(), zero.end(), 0);
    std::vector<int> best(n+1);
    for (int i = 2; i <= size; ++i) ++zero[link[i]];
    int tail = 0;
    for (int i = 2; i <= size; ++i)
        if (zero[i] == 0) one[tail++] = i;
    for (int i = 0; i < tail; ++i) {
        int v = one[i], p = link[v];
        best[occ[v]] = std::max(best[occ[v]], len[v]);
        occ[p] += occ[v];
        if (--zero[p] == 0 && p != 1) one[tail++] = p;
    }
    long long ans = 0;
    int longest = 0;
    for (int i = n; i > 0; --i) {
        longest = std::max(longest, best[i]);
        ans += longest;
    }
    return ans;
}

int main() {
    std::cout << solve(5000000) << '\n';
}
