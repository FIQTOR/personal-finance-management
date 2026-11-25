const { Op } = require('sequelize');

/**
 * Batch-load `creator` and `updater` user names for a list of Sequelize model
 * instances that have `created_by` / `updated_by` foreign keys, avoiding N+1
 * `findByPk` queries inside loops.
 *
 * @param {Array<object>} records
 * @param {import('sequelize').ModelStatic<any>} UserModel
 */
const attachAuditUsers = async (records, UserModel) => {
    if (!Array.isArray(records) || records.length === 0) return;

    const userIds = new Set();
    for (const record of records) {
        if (record.created_by) userIds.add(record.created_by);
        if (record.updated_by) userIds.add(record.updated_by);
    }

    if (userIds.size === 0) return;

    const users = await UserModel.findAll({
        where: { id: { [Op.in]: [...userIds] } },
        attributes: ['id', 'name'],
    });
    const userMap = new Map(users.map((u) => [u.id, { name: u.name }]));

    for (const record of records) {
        if (record.created_by) {
            record.dataValues.creator = userMap.get(record.created_by) || null;
        }
        if (record.updated_by) {
            record.dataValues.updater = userMap.get(record.updated_by) || null;
        }
    }
};

module.exports = attachAuditUsers;
