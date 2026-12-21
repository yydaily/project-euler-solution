#include <iostream>
#include <algorithm>
#include <vector>
using I = long long;
const I MOD = 1000000007;

I maxAnd(int n) {
    I total = 0;
    for (int bit = 1; bit <= n; bit *= 2) {
        int count = 0;
        for (int i = 1; i <= n; ++i) {
            if ((i & bit) != 0) ++count;
        }
        total += (I)bit * (count/2) * ((count+1)/2);
    }
    return total;
}

I maxXor(int n) {
    // For n <= 1000 each endpoint fits in ten bits.
    std::vector<I> edges(n*(n-1)/2);
    int pos = 0;
    for (int i = 1; i <= n; ++i) {
        for (int j = 1; j < i; ++j) {
            I w = (i*i) ^ (j*j);
            edges[pos++] = (w << 20) | (i << 10) | j;
        }
    }
    std::sort(edges.begin(), edges.end());
    std::vector<I> best(n+1);
    I answer = 0;
    for (I edge : edges) {
        I w = edge >> 20;
        int i = (int)(edge >> 10) & 1023, j = (int)edge & 1023;
        I a = best[i], b = best[j];
        best[i] = std::max(a, b+w);
        best[j] = std::max(b, a+w);
        answer = std::max(answer, std::max(a, b)+w);
    }
    return answer;
}

I unreachable(int n) {
    I total = 0;
    for (int bit = 1; bit < n; bit *= 2) {
        int size = n/(2*bit)+1;
        std::vector<I> count(size);
        for (int i = 0; i < n; ++i) {
            if ((i & bit) != 0) ++count[i/(2*bit)];
        }
        for (int x = 0; x < size; ++x) {
            for (int y = 0; y < size; ++y) {
                if ((x ^ y) < size) total += count[x] * count[y] * count[x ^ y];
            }
        }
    }
    return total;
}

I solve(int n) {
    I a = maxAnd(n), b = maxXor(n), c = unreachable(n);
    for (int i = 3; i <= n; ++i) {
        I next = a*b % MOD * c % MOD;
        a = b;
        b = c;
        c = next;
    }
    return c;
}

int main() {
    std::cout << solve(1000) << '\n';
}
