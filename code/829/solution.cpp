#include <iostream>
#include <algorithm>
#include <functional>
#include <map>
#include <queue>
#include <string>
#include <tuple>
#include <vector>
using Int = long long;

// Largest divisor at most sqrt(n).
Int split(Int n) {
    std::vector<Int> div{1};
    Int v = n;
    for (Int p = 2; v > 1; p += (p == 2 ? 1 : 2)) {
        if (p > v/p) p = v;
        auto size = div.size();
        Int power = 1;
        while (v % p == 0) {
            v /= p;
            power *= p;
            for (size_t i = 0; i < size; ++i) {
                Int x = div[i]*power;
                if (x <= n/x) div.push_back(x);
            }
        }
    }
    return *std::max_element(div.begin(), div.end());
}

struct Stream {
    using Entry = std::tuple<Int, Int, size_t>;
    Stream *left = nullptr, *right = nullptr;
    std::vector<Int> values;
    std::priority_queue<Entry, std::vector<Entry>, std::greater<Entry>> heap;
    size_t rows = 0, first = 0;

    Int get(size_t i) {
        while (values.size() <= i) values.push_back(next());
        return values[i];
    }

    Int next() {
        if (!left) {
            for (Int n = values.empty() ? 2 : values.back()+1; ; ++n) {
                bool prime = true;
                for (Int p : values) {
                    if (p*p > n) break;
                    if (n % p == 0) {
                        prime = false;
                        break;
                    }
                }
                if (prime) return n;
            }
        }
        for (;;) {
            // Unopened rows have products at least x squared.
            Int x = left->get(rows);
            while (heap.empty() || x <= std::get<0>(heap.top())/x) {
                while (right->get(first) < x) ++first;
                heap.emplace(x*right->get(first), x, first);
                x = left->get(++rows);
            }
            Int n = std::get<0>(heap.top()), best = split(n);
            bool found = false;
            while (std::get<0>(heap.top()) == n) {
                auto [product, a, j] = heap.top();
                heap.pop();
                found |= best == a;
                heap.emplace(a*right->get(j+1), a, j+1);
            }
            if (found) return n;
        }
    }
};

std::map<std::string, Stream> streams;

std::string shape(Int n) {
    Int x = split(n);
    if (x == 1) return "P";
    auto a = shape(x), b = shape(n/x);
    auto key = "(" + a + b + ")";
    auto& s = streams[key];
    s.left = &streams[a];
    s.right = &streams[b];
    return key;
}

Int solve() {
    Int total = 0;
    for (int n = 2; n <= 31; ++n) {
        Int v = 1;
        for (int i = n; i > 1; i -= 2) v *= i;
        total += streams[shape(v)].get(0);
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
