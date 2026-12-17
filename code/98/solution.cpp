#include <algorithm>
#include <cmath>
#include <fstream>
#include <iomanip>
#include <iostream>
#include <map>
#include <string>
#include <vector>

using Order = std::vector<int>;

// Each character is represented by its first position in the source.
Order positions(const std::string& source, const std::string& target) {
    Order order;
    for (char ch : target)
        order.push_back(source.find(ch));
    return order;
}

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/98/in");
    if (!input)
        return 1;

    std::map<std::string, std::vector<std::string>> groups;
    std::map<Order, std::vector<Order>> orders;
    std::size_t longest = 0;
    std::string word;
    while (input >> std::quoted(word)) {
        std::string key = word;
        std::sort(key.begin(), key.end());
        auto& group = groups[key];
        for (const auto& first : group) {
            if (first != word) {
                orders[positions(first, first)].push_back(positions(first, word));
                longest = std::max(longest, word.size());
            }
        }
        group.push_back(word);
        if (input.peek() == ',')
            input.get();
    }

    long long limit = 1, best = 0;
    for (std::size_t i = 0; i < longest; ++i)
        limit *= 10;
    for (long long root = 1; root * root < limit; ++root) {
        long long square = root * root;
        std::string digits = std::to_string(square);
        auto it = orders.find(positions(digits, digits));
        if (it == orders.end())
            continue;
        for (const auto& order : it->second) {
            if (digits[order.front()] == '0')
                continue;
            long long other = 0;
            for (int i : order)
                other = 10 * other + (digits[i] - '0');
            long long r = std::sqrt(other);
            if (r * r == other)
                best = std::max({best, square, other});
        }
    }
    std::cout << best << '\n';
}
