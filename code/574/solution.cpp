#include <algorithm>
#include <iostream>
#include <vector>
#include <string>

using Wide = __int128;

std::vector<Wide> sums(const std::vector<Wide>& w, int lo, int hi, Wide mod) {
    std::vector<Wide> values{0};
    for (int i = lo; i < hi; ++i) {
        int size = values.size();
        for (int j = 0; j < size; ++j) {
            Wide v = values[j] + w[i];
            values.push_back(v >= mod ? v-mod : v);
        }
    }
    return values;
}

Wide verify(int p, const std::vector<int>& primes) {
    Wide mod = 1;
    for (int q : primes) if (q*q < p) mod *= q;
    if (mod <= p*p) {
        for (long long a = (p+1)/2; a <= p+mod; ++a)
            if (a%p && a*(a-p)%mod == 0) return a;
    }

    std::vector<Wide> weights;
    for (int q : primes) {
        if (q*q >= p) break;
        Wide m = mod/q;
        int t = 1;
        while (m*t%q != p%q) ++t;
        weights.push_back(m*t);
    }
    int mid = weights.size()/2;
    auto right = sums(weights, mid, weights.size(), mod);
    std::sort(right.begin(), right.end());
    Wide best = mod;
    for (Wide x : sums(weights, 0, mid, mod)) {
        for (Wide offset : {x, x-mod}) {
            auto it = std::upper_bound(right.begin(), right.end(), p-offset);
            for (; it != right.end(); ++it) {
                Wide a = offset + *it;
                if (a%p) {
                    best = std::min(best, a);
                    break;
                }
            }
        }
    }
    return best;
}

int main() {
    std::vector<int> primes;
    Wide total = 0;
    for (int p = 2; p < 3800; ++p) {
        bool prime = true;
        for (int q : primes) {
            if (q*q > p) break;
            if (p%q == 0) { prime = false; break; }
        }
        if (prime) {
            primes.push_back(p);
            total += verify(p, primes);
        }
    }
    std::string answer;
    do {
        answer += char('0' + total%10);
        total /= 10;
    } while (total);
    std::reverse(answer.begin(), answer.end());
    std::cout << answer << '\n';
}
