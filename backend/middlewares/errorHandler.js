/**
 * Central error handler middleware.
 *
 * Produces a consistent `{ success, message, data }` error response. Internal
 * error details are logged server-side but never leaked to the client unless
 * the error is an operational AppError.
 */
const AppError = require('../utils/AppError');

// eslint-disable-next-line no-unused-vars
const errorHandler = (err, req, res, next) => {
    let error = err;

    // Normalise known Sequelize, JWT, Multer and JSON parse errors into operational errors.
    if (error.name === 'SequelizeUniqueConstraintError') {
        const field = error.errors?.[0]?.path;
        error = new AppError(
            field ? `${field} already exists` : 'Duplicate value',
            409,
            { code: 'DUPLICATE' }
        );
    } else if (error.name === 'SequelizeValidationError') {
        error = new AppError(
            'Validation error',
            400,
            { code: 'VALIDATION_ERROR', details: error.errors?.map((e) => e.message) }
        );
    } else if (error.name === 'SequelizeForeignKeyConstraintError') {
        error = new AppError(
            'Referenced record does not exist or is in use',
            400,
            { code: 'FOREIGN_KEY_CONSTRAINT' }
        );
    } else if (
        error.name === 'SequelizeConnectionError' ||
        error.name === 'SequelizeConnectionRefusedError' ||
        error.name === 'SequelizeHostNotFoundError' ||
        error.name === 'SequelizeConnectionTimedOutError'
    ) {
        error = new AppError(
            'Database service unavailable',
            503,
            { code: 'SERVICE_UNAVAILABLE', isOperational: false }
        );
    } else if (error.name === 'SequelizeDatabaseError') {
        error = new AppError(
            'Invalid database operation',
            400,
            { code: 'DATABASE_ERROR' }
        );
    } else if (error.name === 'TokenExpiredError') {
        error = new AppError('Token expired', 401, { code: 'TOKEN_EXPIRED' });
    } else if (error.name === 'JsonWebTokenError' || error.name === 'NotBeforeError') {
        error = new AppError('Invalid or corrupted token', 401, { code: 'TOKEN_INVALID' });
    } else if (error.name === 'MulterError') {
        const message =
            error.code === 'LIMIT_FILE_SIZE'
                ? 'Uploaded file exceeds the allowed size limit'
                : error.message || 'File upload error';
        error = new AppError(message, 400, { code: error.code || 'UPLOAD_ERROR' });
    } else if (error.type === 'entity.parse.failed') {
        error = new AppError('Invalid JSON payload', 400, { code: 'INVALID_JSON' });
    }

    if (!(error instanceof AppError)) {
        const status = error.statusCode || error.status || 500;
        error = new AppError(
            status < 500 && error.message ? error.message : 'Internal server error',
            status,
            { isOperational: false }
        );
    }

    // Log full detail server-side.
    // eslint-disable-next-line no-console
    console.error(`[error] ${req.method} ${req.originalUrl} -> ${error.statusCode}: ${err.message}`);

    const body = {
        success: false,
        message: error.message,
        data: null,
    };

    if (error.code) body.code = error.code;
    if (error.details) body.errors = error.details;
    // Only expose the stack when explicitly debugging (never by default).
    if (process.env.DEBUG_ERRORS === 'true' && error.stack) body.stack = error.stack;

    return res.status(error.statusCode || 500).json(body);
};

module.exports = errorHandler;
