#include <algorithm>
#include <iostream>
#include <map>
#include <vector>

using Int = long long;
constexpr Int target = 6'227'020'800LL;  // 13!
std::vector<Int> primes, answers;
std::map<Int, std::vector<Int>> cache;

bool prime(Int n) {
    if (n % 2 == 0) return n == 2;
    for (Int p = 3; p * p <= n; p += 2) {
        if (n % p == 0) return false;
    }
    return true;
}

const std::vector<Int>& candidates(Int rem) {
    auto [it, fresh] = cache.try_emplace(rem);
    if (fresh) {
        // The largest remaining prime factor of n must cover this factor of rem.
        int largest = 2;
        for (int q : {3, 5, 7, 11, 13}) {
            if (rem % q == 0) largest = q;
        }
        for (Int p : primes) {
            if (p >= largest && rem % (p - 1) == 0) it->second.push_back(p);
        }
    }
    return it->second;
}

void search(Int rem, Int bound, Int value) {
    if (rem == 1) {
        answers.push_back(value);
        if (bound > 2) answers.push_back(2 * value);  // phi(2) = 1
        return;
    }
    for (Int p : candidates(rem)) {
        if (p >= bound) break;
        Int rest = rem / (p - 1), product = value * p;
        while (true) {
            search(rest, p, product);
            if (rest % p != 0) break;
            rest /= p;
            product *= p;
        }
    }
}

int main() {
    for (Int d = 1; d * d <= target; ++d) {
        if (target % d != 0) continue;
        if (prime(d + 1)) primes.push_back(d + 1);
        if (d != target / d && prime(target / d + 1)) primes.push_back(target / d + 1);
    }
    std::sort(primes.begin(), primes.end());
    search(target, target + 2, 1);
    std::sort(answers.begin(), answers.end());
    std::cout << answers.at(149999) << '\n';
}
