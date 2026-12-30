#include <algorithm>
#include <iostream>
#include <queue>
#include <string>
#include <unordered_map>
#include <utility>
#include <vector>

const std::string start = ".RBB" "RRBB" "RRBB" "RRBB";
const std::string target = ".BRB" "BRBR" "RBRB" "BRBR";
constexpr int mod = 100'000'007;
using Distances = std::unordered_map<std::string, int>;

std::vector<std::pair<std::string, char>> moves(std::string board) {
    int blank = board.find('.');
    // The letter describes the tile, which moves opposite to the blank.
    const int steps[] = {1, -1, 4, -4};
    std::vector<std::pair<std::string, char>> result;
    for (int i = 0; i < 4; ++i) {
        int tile = blank + steps[i];
        if (tile < 0 || tile >= 16 || (i < 2 && tile / 4 != blank / 4)) continue;
        std::swap(board[blank], board[tile]);
        result.emplace_back(board, "LRUD"[i]);
        std::swap(board[blank], board[tile]);
    }
    return result;
}

long long visit(const std::string& board, long long checksum, const Distances& distance) {
    if (board == target) return checksum;
    long long total = 0;
    int next_distance = distance.at(board) - 1;
    for (const auto& [next, letter] : moves(board)) {
        auto it = distance.find(next);
        if (it != distance.end() && it->second == next_distance) {
            total += visit(next, (243 * checksum + letter) % mod, distance);
        }
    }
    return total;
}

int main() {
    Distances distances[2] = {{{start, 0}}, {{target, 0}}};
    std::vector<std::string> layers[2] = {{start}, {target}};
    std::queue<std::string> meeting;
    if (start == target) meeting.push(start);
    while (meeting.empty()) {
        int side = layers[0].size() <= layers[1].size() ? 0 : 1;
        auto& current = distances[side];
        const auto& other = distances[1 - side];
        std::vector<std::string> following;
        // Finish the whole layer so all shortest-path intersections survive.
        for (const auto& board : layers[side]) {
            int depth = current.at(board) + 1;
            for (const auto& [next, letter] : moves(board)) {
                if (!current.emplace(next, depth).second) continue;
                following.push_back(next);
                if (other.count(next)) meeting.push(next);
            }
        }
        layers[side].swap(following);
    }

    // Extend distances to the target along all shortest prefixes.
    const auto& forward = distances[0];
    auto& distance = distances[1];
    while (!meeting.empty()) {
        auto board = meeting.front();
        meeting.pop();
        int depth = forward.at(board) - 1;
        for (const auto& [next, letter] : moves(board)) {
            auto it = forward.find(next);
            if (it != forward.end() && it->second == depth &&
                distance.emplace(next, distance.at(board) + 1).second) {
                meeting.push(next);
            }
        }
    }
    std::cout << visit(start, 0, distance) << '\n';
}
