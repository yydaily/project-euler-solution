#include <iostream>
#include <vector>
#include <unordered_map>
using I = long long;
const I BASE = 1LL << 46;
const I UNIT = 2048;

I solve(int n) {
    std::vector<I> table(n+1);
    std::unordered_map<I,I> freq, pairs;
    for (int i = 1; i <= n; ++i) {
        int q = i/3, r = i%3;
        I key = table[q], f = key/BASE;
        if (r == 1) key += UNIT*BASE;
        else if (r == 2) key ^= 1;
        else if (f > 0) key -= (f >= 2*UNIT ? UNIT : f/2)*BASE;
        else {
            key &= 1;
            int bit = 1;
            for (; q > 0; q /= 3) {
                if (q%3 == 2) key += 1LL << bit;
                else bit += 5;
            }
        }
        table[i] = key;
        ++freq[key];
    }

    for (auto [a,x] : freq) {
        pairs[2*(a & ~1LL)] += x*(x+1)/2;
        for (auto [b,y] : freq) {
            if (b < a) pairs[a+b-2*(a & b & 1)] += x*y;
        }
    }
    I answer = 0;
    for (auto [key,count] : pairs) answer += count*count;
    return answer;
}

int main() {
    std::cout << solve(100000) << '\n';
}
